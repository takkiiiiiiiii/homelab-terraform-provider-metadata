package client

import (
	"context"
	"fmt"
)

func Lookup[T any](ctx context.Context, c *Client, collection string, id ID, name string, getName func(T) string) (T, error) {
	var result T
	if id != "" {
		if _, err := ParseID(string(id)); err != nil {
			return result, err
		}
		err := c.Do(ctx, "GET", collection+"/"+string(id), nil, &result)
		return result, err
	}
	var all []T
	if err := c.Do(ctx, "GET", collection, nil, &all); err != nil {
		return result, err
	}
	count := 0
	for _, item := range all {
		if getName(item) == name {
			result = item
			count++
		}
	}
	if count != 1 {
		return result, fmt.Errorf("expected one exact name match in %s, found %d", collection, count)
	}
	return result, nil
}
