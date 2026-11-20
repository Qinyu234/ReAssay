package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProjectKey(t *testing.T) {
	cases := map[string]string{
		`C:\Users\Public\WorkPlace\ReAssay`: "--C-Users-Public-WorkPlace-ReAssay--",
		`/home/me/proj`:                     "--home-me-proj--",
		`/home/me/my proj`:                  "--home-me-my~0020proj--",
	}
	for cwd, want := range cases {
		if got := ProjectKey(cwd); got != want {
			t.Errorf("ProjectKey(%q) = %q, want %q", cwd, got, want)
		}
	}
}

func TestRoot(t *testing.T) {
	dir := t.TempDir()
	child := filepath.Join(dir, "a", "b")
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := Root(child); got != child {
		t.Fatalf("没有 .env 时应当返回原目录，得到 %q", got)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("X=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := Root(child); got != dir {
		t.Fatalf("应当找到带 .env 的根 %q，得到 %q", dir, got)
	}
}
