package world

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

const (
	defaultScaleFiles = 2000
	largeScaleFiles   = 20000
)

var scaleBody = bytes.Repeat([]byte("func scale() int { return 1 } // before-image\n"), 32)

func scalePath(index int) string {
	return fmt.Sprintf("dir-%02d/file-%05d.txt", index%100, index)
}

func scaleContent(index int) []byte {
	content := []byte(fmt.Sprintf("// file %05d\n", index))
	return append(content, scaleBody...)
}

func buildScaleWorld(t *testing.T, w *World, count int, shared []byte) {
	t.Helper()
	root := w.Root()
	for dir := 0; dir < 100; dir++ {
		if err := os.MkdirAll(filepath.Join(root, fmt.Sprintf("dir-%02d", dir)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for index := 0; index < count; index++ {
		path := filepath.Join(root, filepath.FromSlash(scalePath(index)))
		if err := os.WriteFile(path, scaleContent(index), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if shared != nil {
		if err := os.WriteFile(filepath.Join(root, "shared.txt"), shared, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
