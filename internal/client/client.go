package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	endpoint, seed, token string
	http                  *http.Client
}

func New(endpoint, seed, token string, timeout time.Duration) (*Client, error) {
	for _, raw := range []string{endpoint, seed} {
		u, e := url.Parse(raw)
		if e != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || strings.ContainsAny(raw, "?#") {
			return nil, errors.New("expected an absolute HTTP(S) endpoint without credentials, query or fragment")
		}
	}
	if strings.TrimSpace(token) == "" || timeout <= 0 {
		return nil, errors.New("a management token and positive timeout are required")
	}
	return &Client{strings.TrimRight(endpoint, "/") + "/api/v1/", strings.TrimRight(seed, "/"), token, &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func (c *Client) SeedURL(id, token string) string {
	return c.seed + "/nocloud/" + url.PathEscape(id) + "/" + url.PathEscape(token) + "/"
}

func (c *Client) VerifySeed(ctx context.Context, id, token string) error {
	return c.run(ctx, "GET", c.SeedURL(id, token)+"meta-data", nil, nil, false)
}

func (c *Client) Do(ctx context.Context, method, path string, input, output any) error {
	var data []byte
	var err error
	if input != nil {
		data, err = json.Marshal(input)
		if err != nil {
			return errors.New("invalid API request data")
		}
	}
	return c.run(ctx, method, c.endpoint+path, data, output, true)
}

type APIError struct {
	Status int
	Code   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("Metadata API returned HTTP %d (%s): %s", e.Status, e.Code, http.StatusText(e.Status))
}

func Missing(err error) bool {
	var e *APIError
	return errors.As(err, &e) && e.Status == 404 && e.Code == "NOT_FOUND"
}

var errTransport = errors.New("metadata service communication failed")

func Uncertain(err error) bool {
	var api *APIError
	return err != nil && (!errors.As(err, &api) || api.Status >= 500)
}

func (c *Client) run(ctx context.Context, method, address string, data []byte, out any, management bool) error {
	for attempt := 0; ; attempt++ {
		err := c.attempt(ctx, method, address, data, out, management)
		var api *APIError
		transient := errors.Is(err, errTransport) || (errors.As(err, &api) && api.Status == 503)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !transient || method == "POST" || attempt == 2 {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After((100 * time.Millisecond) << attempt):
		}
	}
}

func (c *Client) attempt(ctx context.Context, method, address string, data []byte, out any, management bool) error {
	req, e := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(data))
	if e != nil {
		return errors.New("invalid request URL")
	}
	if management {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if data != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, e := c.http.Do(req)
	if e != nil {
		return errTransport
	}
	defer resp.Body.Close()
	const limit = 8 << 20
	b, e := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if e != nil {
		return errTransport
	}
	if len(b) > limit {
		return errors.New("metadata response exceeds size limit")
	}
	if resp.StatusCode >= 300 || resp.StatusCode < 200 {
		var problem struct{ Error struct{ Code string } }
		_ = json.Unmarshal(b, &problem)
		code := "UNEXPECTED_RESPONSE"
		switch problem.Error.Code {
		case "NOT_FOUND", "INVALID_REQUEST", "UNAUTHORIZED", "IP_ADDRESS_CONFLICT", "CONFLICT", "UNAVAILABLE", "INTERNAL_ERROR", "INVALID_NETWORK", "UNSUPPORTED_MEDIA_TYPE", "BODY_TOO_LARGE":
			code = problem.Error.Code
		}
		return &APIError{resp.StatusCode, code}
	}
	expected := resp.StatusCode == 200
	switch method {
	case "PUT":
		expected = expected || resp.StatusCode == 201
	case "POST":
		expected = resp.StatusCode == 201
	case "DELETE":
		expected = resp.StatusCode == 204
	}
	if !expected {
		return errors.New("unexpected metadata success status")
	}
	if out != nil && (bytes.Equal(bytes.TrimSpace(b), []byte("null")) || json.Unmarshal(b, out) != nil) {
		return errors.New("invalid metadata JSON response")
	}
	return nil
}
