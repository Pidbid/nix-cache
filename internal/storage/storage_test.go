package storage_test

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/johannesboyne/gofakes3"

	"github.com/firefly-engineering/nix-cache/internal/cachetest"
	"github.com/firefly-engineering/nix-cache/internal/storage"
)

// adapters open an empty storage, and tell the time it gives an object created now.
var adapters = map[string]func(t *testing.T) (storage.Storage, func() time.Time){
	"directory": func(t *testing.T) (storage.Storage, func() time.Time) {
		dir, _ := openDir(t)
		return dir, time.Now
	},
	"S3": func(t *testing.T) (storage.Storage, func() time.Time) {
		return storage.NewS3(cachetest.NewBucket(t).Config), func() time.Time { return cachetest.Now }
	},
}

// onEach runs a test on every adapter.
func onEach(t *testing.T, test func(t *testing.T, st storage.Storage, now func() time.Time)) {
	for name, open := range adapters {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			st, now := open(t)
			test(t, st, now)
		})
	}
}

func TestListsWhatItWrote(t *testing.T) {
	t.Parallel()
	onEach(t, func(t *testing.T, st storage.Storage, now func() time.Time) {
		before := now().Truncate(time.Second) // S3's times are to the second
		for key, data := range map[string]string{"nar/b.nar": "bb", "nar/a.nar": "a", "narrow": "", "x.narinfo": "xxx"} {
			if err := st.Write(t.Context(), key, []byte(data)); err != nil {
				t.Fatal(err)
			}
		}
		after := now()
		for _, tc := range []struct {
			prefix string
			want   []string
		}{
			{"", []string{"nar/a.nar", "nar/b.nar", "narrow", "x.narinfo"}},
			{"nar/", []string{"nar/a.nar", "nar/b.nar"}},
			{"nar", []string{"nar/a.nar", "nar/b.nar", "narrow"}}, // a prefix of the key, not a directory
			{"roots/", nil},
		} {
			objects, err := st.List(t.Context(), tc.prefix)
			if err != nil {
				t.Fatal(err)
			}
			var keys []string
			for _, o := range objects {
				keys = append(keys, o.Key)
				if o.Created.Before(before) || o.Created.After(after) {
					t.Errorf("%s was created %v, want between %v and %v", o.Key, o.Created, before, after)
				}
				if o.Key == "nar/b.nar" && o.Size != 2 {
					t.Errorf("the size of %s is %d, want 2", o.Key, o.Size)
				}
			}
			if !slices.Equal(keys, tc.want) {
				t.Errorf("List(%q) = %q, want %q", tc.prefix, keys, tc.want)
			}
		}
	})
}

func TestReadsWritesAndDeletes(t *testing.T) {
	t.Parallel()
	onEach(t, func(t *testing.T, st storage.Storage, _ func() time.Time) {
		const key = "roots/o/r/feature/a b+c/c-job" // a ref may hold what a URL escapes
		for _, data := range []string{"one", "two"} {
			if err := st.Write(t.Context(), key, []byte(data)); err != nil {
				t.Fatal(err)
			}
			if got, err := st.Read(t.Context(), key); err != nil || string(got) != data {
				t.Errorf("Read = %q, %v, want %q", got, err, data)
			}
		}
		for range 2 { // the second time there is nothing to delete
			if err := st.Delete(t.Context(), key); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := st.Read(t.Context(), key); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("Read of a deleted object: %v, want fs.ErrNotExist", err)
		}
	})
}

func TestCreateLeavesAnExistingObject(t *testing.T) {
	t.Parallel()
	onEach(t, func(t *testing.T, st storage.Storage, _ func() time.Time) {
		const key = "locks/sweep"
		if err := st.Create(t.Context(), key, []byte("first")); err != nil {
			t.Fatal(err)
		}
		if err := st.Create(t.Context(), key, []byte("second")); !errors.Is(err, fs.ErrExist) {
			t.Errorf("Create over an object: %v, want fs.ErrExist", err)
		}
		if got, err := st.Read(t.Context(), key); err != nil || string(got) != "first" {
			t.Errorf("Read = %q, %v, want the first content", got, err)
		}
		if objects, err := st.List(t.Context(), ""); err != nil || len(objects) != 1 {
			t.Errorf("List = %+v, %v, want one object", objects, err)
		}
		if err := st.Delete(t.Context(), key); err != nil {
			t.Fatal(err)
		}
		if err := st.Create(t.Context(), key, nil); err != nil {
			t.Errorf("Create after a delete: %v", err)
		}
	})
}

func TestConcurrentCreatesHaveOneWinner(t *testing.T) {
	t.Parallel()
	onEach(t, func(t *testing.T, st storage.Storage, _ func() time.Time) {
		var won atomic.Int32
		var wg sync.WaitGroup
		for i := range 16 {
			wg.Go(func() {
				err := st.Create(t.Context(), "locks/sweep", fmt.Append(nil, i))
				if err == nil {
					won.Add(1)
				} else if !errors.Is(err, fs.ErrExist) {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		if won.Load() != 1 {
			t.Errorf("%d creates succeeded, want 1", won.Load())
		}
	})
}

func TestS3ListsPastOnePage(t *testing.T) {
	t.Parallel()
	st := storage.NewS3(cachetest.NewBucket(t).Config)
	const n = 1001 // a page holds 1000
	for i := range n {
		if err := st.Write(t.Context(), fmt.Sprintf("nar/%04d", i), nil); err != nil {
			t.Fatal(err)
		}
	}
	if objects, err := st.List(t.Context(), "nar/"); err != nil || len(objects) != n {
		t.Errorf("List returned %d objects, %v, want %d", len(objects), err, n)
	}
}

func TestS3CreateRetriesAConflict(t *testing.T) {
	t.Parallel()
	var refused atomic.Bool
	st := storage.NewS3(cachetest.NewBucket(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if refused.CompareAndSwap(false, true) {
				w.WriteHeader(http.StatusConflict)
				fmt.Fprintf(w, "<Error><Code>%s</Code></Error>", gofakes3.ErrConditionalRequestConflict) //nolint:errcheck // a test server's answer
				return
			}
			next.ServeHTTP(w, r)
		})
	}).Config)
	if err := st.Create(t.Context(), "locks/sweep", []byte("x")); err != nil || !refused.Load() {
		t.Errorf("Create = %v, refused first: %v", err, refused.Load())
	}
}

func TestS3MissingBucketIsNotAMissingObject(t *testing.T) {
	t.Parallel()
	cfg := cachetest.NewBucket(t).Config
	cfg.Bucket = "absent"
	if _, err := storage.NewS3(cfg).Read(t.Context(), "locks/sweep"); err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Read = %v, want an error that is not fs.ErrNotExist", err)
	}
}
