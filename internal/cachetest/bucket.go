package cachetest

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/johannesboyne/gofakes3"
	"github.com/johannesboyne/gofakes3/backend/s3mem"

	"github.com/firefly-engineering/nix-cache/internal/storage"
)

// Bucket is an empty bucket of an S3 server that runs in the test.
type Bucket struct {
	Config storage.S3Config

	clock gofakes3.TimeSourceAdvancer
}

// NewBucket starts the server. Each middleware wraps its handler.
func NewBucket(t *testing.T, middleware ...func(http.Handler) http.Handler) *Bucket {
	t.Helper()
	clock := gofakes3.FixedTimeSource(Now)
	backend := s3mem.New(s3mem.WithTimeSource(clock))
	const name = "cache"
	if err := backend.CreateBucket(name); err != nil {
		t.Fatal(err)
	}
	handler := gofakes3.New(backend).Server()
	for _, wrap := range middleware {
		handler = wrap(handler)
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return &Bucket{
		Config: storage.S3Config{
			Endpoint:    server.URL,
			Region:      "auto",
			Bucket:      name,
			Credentials: aws.Credentials{AccessKeyID: "id", SecretAccessKey: "secret"},
			HTTP:        server.Client(),
		},
		clock: clock,
	}
}

// Advance moves the time the server gives new objects, which starts at Now.
func (b *Bucket) Advance(by time.Duration) { b.clock.Advance(by) }
