package world

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func assertJunctionAccessRejected(t *testing.T, w *World, outside string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(w.Root(), "link")
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, outside).CombinedOutput(); err != nil {
		t.Skipf("cannot create junction: %v: %s", err, out)
	}
	defer os.Remove(link)

	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if !isLinkInfo(info) {
		t.Fatalf("junction mode %v not recognized as a link", info.Mode())
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Logf("verified: os.Lstat(junction).Mode() = %v (ModeIrregular, not ModeSymlink)", info.Mode())
	}

	if _, err := w.Read("link/secret.txt"); !errors.Is(err, ErrEscapes) {
		t.Fatalf("Read through junction = %v, want ErrEscapes", err)
	}
	if _, err := w.Read("link"); !errors.Is(err, ErrEscapes) {
		t.Fatalf("Read(junction itself) = %v, want ErrEscapes", err)
	}
	if err := w.WriteBytes("link/evil.txt", []byte("pwn")); !errors.Is(err, ErrEscapes) {
		t.Fatalf("WriteBytes through junction = %v, want ErrEscapes", err)
	}
	if _, err := os.Lstat(filepath.Join(outside, "evil.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("write escaped through junction: %v", err)
	}
	if ok, err := w.ExistsFile("link/secret.txt"); ok || !errors.Is(err, ErrEscapes) {
		t.Fatalf("ExistsFile through junction = %v, %v", ok, err)
	}
}
