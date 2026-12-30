package sweep

import (
	"testing"
	"time"

	"github.com/firefly-engineering/nix-cache/internal/storage"
)

func TestKeptRootsFilesKeepsNewestPerJob(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	files := []storage.Object{
		{Key: "roots/o/r/main/old-linux", Created: now.Add(-100 * 24 * time.Hour)},
		{Key: "roots/o/r/main/new-linux", Created: now.Add(-90 * 24 * time.Hour)},
		{Key: "roots/o/r/main/old-arm", Created: now.Add(-100 * 24 * time.Hour)},
		{Key: "roots/o/r/main/new-arm", Created: now.Add(-80 * 24 * time.Hour)},
	}
	got := keptRootsFiles(files, now, 30*24*time.Hour)
	for _, key := range []string{"roots/o/r/main/new-linux", "roots/o/r/main/new-arm"} {
		if !got[key] {
			t.Errorf("keptRootsFiles() omitted %s", key)
		}
	}
	for _, key := range []string{"roots/o/r/main/old-linux", "roots/o/r/main/old-arm"} {
		if got[key] {
			t.Errorf("keptRootsFiles() kept stale %s", key)
		}
	}
}
