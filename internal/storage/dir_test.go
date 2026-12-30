package storage_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/firefly-engineering/nix-cache/internal/storage"
)

func openDir(t *testing.T) (*storage.Dir, string) {
	t.Helper()
	root := t.TempDir()
	dir, err := storage.OpenDir(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := dir.Close(); err != nil {
			t.Error(err)
		}
	})
	return dir, root
}

func TestDirListsWhatItWrote(t *testing.T) {
	t.Parallel()
	dir, root := openDir(t)
	for key, data := range map[string]string{"nar/b.nar": "bb", "nar/a.nar": "a", "narrow": "", "x.narinfo": "xxx"} {
		if err := dir.Write(t.Context(), key, []byte(data)); err != nil {
			t.Fatal(err)
		}
	}
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(filepath.Join(root, "nar", "a.nar"), created, created); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		prefix string
		want   []string
	}{
		{"", []string{"nar/a.nar", "nar/b.nar", "narrow", "x.narinfo"}},
		{"nar/", []string{"nar/a.nar", "nar/b.nar"}},
		{"nar", []string{"nar/a.nar", "nar/b.nar", "narrow"}}, // a prefix of the key, not a directory
		{"roots/", nil},
	} {
		objects, err := dir.List(t.Context(), tc.prefix)
		if err != nil {
			t.Fatal(err)
		}
		var keys []string
		for _, o := range objects {
			keys = append(keys, o.Key)
			if o.Key == "nar/a.nar" && (o.Size != 1 || !o.Created.Equal(created)) {
				t.Errorf("nar/a.nar = %+v, want size 1, created %v", o, created)
			}
		}
		if !slices.Equal(keys, tc.want) {
			t.Errorf("List(%q) = %q, want %q", tc.prefix, keys, tc.want)
		}
	}
}

func TestDirReadsWritesAndDeletes(t *testing.T) {
	t.Parallel()
	dir, _ := openDir(t)
	const key = "roots/o/r/main/c-job"
	for _, data := range []string{"one", "two"} {
		if err := dir.Write(t.Context(), key, []byte(data)); err != nil {
			t.Fatal(err)
		}
		if got, err := dir.Read(t.Context(), key); err != nil || string(got) != data {
			t.Errorf("Read = %q, %v, want %q", got, err, data)
		}
	}
	if err := dir.Delete(t.Context(), key); err != nil {
		t.Fatal(err)
	}
	if _, err := dir.Read(t.Context(), key); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Read of a deleted object: %v, want fs.ErrNotExist", err)
	}
}

func TestDirStaysInside(t *testing.T) {
	t.Parallel()
	dir, root := openDir(t)
	outside := filepath.Join(filepath.Dir(root), "outside")
	if err := os.WriteFile(outside, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := dir.Delete(t.Context(), "../outside"); err == nil {
		t.Error("Delete reached outside the directory")
	}
	if _, err := os.Stat(outside); err != nil {
		t.Error(err)
	}
}

func TestOpenDirNeedsADirectory(t *testing.T) {
	t.Parallel()
	if _, err := storage.OpenDir(filepath.Join(t.TempDir(), "absent")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("OpenDir = %v, want fs.ErrNotExist", err)
	}
}

func TestDirHidesAnInterruptedWrite(t *testing.T) {
	t.Parallel()
	dir, root := openDir(t)
	const key = "roots/o/r/main/c-job"
	// A directory in the way of the key makes the write stop between its two steps.
	if err := os.MkdirAll(filepath.Join(root, key, "in-the-way"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := dir.Write(t.Context(), key, []byte("x")); err == nil {
		t.Fatal("Write replaced a directory")
	}
	// What a killed write leaves.
	if err := os.WriteFile(filepath.Join(root, ".tmp-killed"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if objects, err := dir.List(t.Context(), ""); err != nil || len(objects) != 0 {
		t.Errorf("List = %+v, %v, want nothing", objects, err)
	}
}

func TestDirRefusesASymlink(t *testing.T) {
	t.Parallel()
	dir, root := openDir(t)
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "roots")); err != nil {
		t.Fatal(err)
	}
	if objects, err := dir.List(t.Context(), ""); err == nil {
		t.Errorf("List = %+v, want an error: it cannot see what is behind the link", objects)
	}
}
