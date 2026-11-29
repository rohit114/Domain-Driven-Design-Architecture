package kernel

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
)

// ID is an opaque identifier shared across bounded contexts.
type ID string

func NewID() ID {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return ID(hex.EncodeToString(b))
}

func ParseID(s string) (ID, error) {
	if s == "" {
		return "", errors.New("kernel: empty id")
	}
	return ID(s), nil
}

func (i ID) String() string { return string(i) }
