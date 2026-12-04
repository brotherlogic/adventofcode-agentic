// Package store defines the persistent key-value storage boundary for the controller.
package store

import (
	"context"
	"errors"
)

// ErrNotFound is returned when a requested key does not exist in the store.
var ErrNotFound = errors.New("store: key not found")

// Store is the narrow persistence interface used by the controller.
type Store interface {
	Read(ctx context.Context, key string) ([]byte, error)
	Write(ctx context.Context, key string, val []byte) error
	Delete(ctx context.Context, key string) error
	GetKeys(ctx context.Context, prefix string) ([]string, error)
}
