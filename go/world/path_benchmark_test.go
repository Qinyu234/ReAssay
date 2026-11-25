package world

import (
	"os"
	"path/filepath"
	"testing"
)

func benchmarkWorld(b *testing.B) *World {
	b.Helper()
	w, err := Open(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	if err := w.WriteBytes("dir/sub/file.txt", []byte("x")); err != nil {
		b.Fatal(err)
	}
	return w
}

func BenchmarkResolveCaseCheck(b *testing.B) {
	w := benchmarkWorld(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := w.resolve("dir/sub/file.txt", false); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkResolveColdCaseCheck(b *testing.B) {
	w := benchmarkWorld(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.invalidateNames()
		if _, err := w.resolve("dir/sub/file.txt", false); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkResolveLegacy(b *testing.B) {
	w := benchmarkWorld(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := legacyResolve(w, "dir/sub/file.txt"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkReadDirParent(b *testing.B) {
	w := benchmarkWorld(b)
	dir := filepath.Join(w.Root(), "dir", "sub")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := os.ReadDir(dir); err != nil {
			b.Fatal(err)
		}
	}
}
