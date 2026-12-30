// Package storage is the bucket a cache lives in, reduced to what the commands need of it.
package storage

import (
	"context"
	"time"
)

// Object is one stored object, without its content.
type Object struct {
	Key     string
	Size    int64
	Created time.Time
}

// Storage holds objects under keys whose parts are separated by slashes.
type Storage interface {
	// List returns the objects whose key starts with prefix, sorted by key.
	List(ctx context.Context, prefix string) ([]Object, error)
	// Read returns an object's content, or an error that is fs.ErrNotExist when there is none.
	Read(ctx context.Context, key string) ([]byte, error)
	// Write creates an object or replaces it. A reader sees all of the content or none.
	Write(ctx context.Context, key string, data []byte) error
	// Delete removes an object.
	Delete(ctx context.Context, key string) error
}
