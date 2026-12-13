package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestUnsignedID(t *testing.T) {
	for _, s := range []string{"1", "9007199254740993", "18446744073709551615"} {
		b, e := json.Marshal(ID(s))
		if e != nil || string(b) != s {
			t.Fatal(s, e)
		}
		var id ID
		if e = json.Unmarshal(b, &id); e != nil || string(id) != s {
			t.Fatal(s, e)
		}
	}
	for _, s := range []string{"0", "18446744073709551616", "01", "-1", "1e3", "1.0"} {
		if _, e := ParseID(s); e == nil {
			t.Fatal("accepted", s)
		}
	}
}

func testClient(t *testing.T, base string) *Client {
	t.Helper()
	c, e := New(base, base+"/guest/", "test-only", time.Second)
	if e != nil {
		t.Fatal(e)
	}
	return c
}

func TestRetryAndReplay(t *testing.T) {
	for _, tc := range []struct {
		method           string
		status, attempts int
	}{{"PUT", 503, 3}, {"DELETE", 503, 3}, {"GET", 503, 3}, {"POST", 503, 1}, {"PUT", 409, 1}, {"GET", 401, 1}, {"PUT", 422, 1}, {"GET", 500, 1}} {
		t.Run(fmt.Sprintf("%s-%d", tc.method, tc.status), func(t *testing.T) {
			var attempts atomic.Int32
			input := KeyInput{Name: "name", PublicKey: "fixture"}
			want, _ := json.Marshal(input)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attempts.Add(1)
				body, _ := io.ReadAll(r.Body)
				if r.Header.Get("Authorization") != "Bearer test-only" || r.Header.Get("Content-Type") != "application/json" || !bytes.Equal(body, want) {
					t.Error("request changed")
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, `{"error":{"code":"secret-code","message":"secret-message"}}`)
			}))
			defer srv.Close()
			err := testClient(t, srv.URL).Do(t.Context(), tc.method, "fixture", input, nil)
			if err == nil || strings.Contains(err.Error(), "secret") || int(attempts.Load()) != tc.attempts {
				t.Fatalf("attempts=%d, err=%v", attempts.Load(), err)
			}
		})
	}
}

func TestSeedAndRedirect(t *testing.T) {
	var leaked atomic.Bool
	dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { leaked.Store(true) }))
	defer dest.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("management token sent to seed")
		}
		http.Redirect(w, r, dest.URL, http.StatusTemporaryRedirect)
	}))
	defer srv.Close()
	c := testClient(t, srv.URL)
	if c.SeedURL("id", "secret") != srv.URL+"/guest/nocloud/id/secret/" {
		t.Fatal("unexpected seed URL")
	}
	err := c.VerifySeed(t.Context(), "id", "secret")
	if err == nil || strings.Contains(err.Error(), "secret") || leaked.Load() {
		t.Fatal("unsafe redirect or diagnostic")
	}
}

func TestConfirmedMissing(t *testing.T) {
	for _, tc := range []struct {
		body    string
		missing bool
	}{{"proxy page", false}, {`{"error":{"code":"NOT_FOUND"}}`, true}} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(404); fmt.Fprint(w, tc.body) }))
		err := testClient(t, srv.URL).Do(t.Context(), "DELETE", "instances/id", nil, nil)
		srv.Close()
		if Missing(err) != tc.missing {
			t.Fatal(err)
		}
	}
}

func TestCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := testClient(t, "http://localhost").Do(ctx, "GET", "networks", nil, nil)
	if err != context.Canceled {
		t.Fatal(err)
	}
}
