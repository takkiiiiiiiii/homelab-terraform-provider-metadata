package client

import (
	"errors"
	"strconv"
)

// ID preserves the entire unsigned BIGINT range across JSON and Terraform.
type ID string

func ParseID(s string) (ID, error) {
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil || n == 0 || strconv.FormatUint(n, 10) != s {
		return "", errors.New("expected a positive canonical decimal uint64")
	}
	return ID(s), nil
}

func (id ID) MarshalJSON() ([]byte, error) { v, e := ParseID(string(id)); return []byte(v), e }
func (id *ID) UnmarshalJSON(b []byte) error {
	v, e := ParseID(string(b))
	if e == nil {
		*id = v
	}
	return e
}
