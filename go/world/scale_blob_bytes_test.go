package world

import (
	"io/fs"
	"path/filepath"
	"testing"
)

func blobBytes(t *testing.T, w *World) int64 {
	t.Helper()
	var total int64
	err := filepath.WalkDir(filepath.Join(w.objects.root, "blobs"),
		func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				return nil
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			total += info.Size()
			return nil
		})
	if err != nil {
		t.Fatal(err)
	}
	return total
}
