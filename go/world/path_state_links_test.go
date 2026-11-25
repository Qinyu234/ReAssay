package world

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func assertStateJunctionsRejected(t *testing.T, outside string) {
	t.Helper()
	stateRoot := t.TempDir()
	stateLink := filepath.Join(stateRoot, StateDir)
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", stateLink, outside).CombinedOutput(); err != nil {
		t.Skipf("cannot create state junction: %v: %s", err, out)
	}
	defer os.Remove(stateLink)
	if _, err := Open(stateRoot); !errors.Is(err, ErrEscapes) {
		t.Fatalf("Open with junction %s = %v, want ErrEscapes", StateDir, err)
	}
	hiddenRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(hiddenRoot, StateDir), 0o755); err != nil {
		t.Fatal(err)
	}
	hiddenLink := filepath.Join(hiddenRoot, StateDir, "hidden")
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", hiddenLink, outside).CombinedOutput(); err != nil {
		t.Skipf("cannot create hidden junction: %v: %s", err, out)
	}
	defer os.Remove(hiddenLink)
	if _, err := Open(hiddenRoot); !errors.Is(err, ErrEscapes) {
		t.Fatalf("Open with junction %s/hidden = %v, want ErrEscapes", StateDir, err)
	}
}

func assertFileSymlinkRejected(t *testing.T, w *World, outside string) {
	t.Helper()
	target := filepath.Join(outside, "secret.txt")
	fileLink := filepath.Join(w.Root(), "file-link.txt")
	if out, err := exec.Command("cmd", "/c", "mklink", fileLink, target).CombinedOutput(); err == nil {
		defer os.Remove(fileLink)
		if _, err := w.Read("file-link.txt"); !errors.Is(err, ErrEscapes) {
			t.Fatalf("Read(file symlink) = %v, want ErrEscapes", err)
		}
		files, err := w.List()
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range files {
			if name == "file-link.txt" {
				t.Fatalf("file symlink leaked into List: %v", files)
			}
		}
	} else {
		t.Logf("file symlink not created (expected without developer mode/admin): %s", out)
	}
}
