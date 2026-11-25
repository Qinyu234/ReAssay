package cases

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type reassayLite66c083bCapture struct {
	v0 *testing.T
}

func (c *reassayLite66c083bCapture) reassayLite66c083b(t *testing.T) {
	dir := c.v0.TempDir()
	path := filepath.Join(dir, "sample.js")
	if err := os.WriteFile(path, []byte("export const value = 1;\n// comment\n"), 0o644); err != nil {
		c.v0.
			Fatal(err)
	}
	if err := CheckSources(dir); err == nil || !strings.Contains(err.Error(), "comments") {
		c.v0.
			Fatalf("expected comment rejection, got %v", err)
	}
}

type reassayLit1da87771Capture struct {
	v0 *testing.T
}

func (c *reassayLit1da87771Capture) reassayLit1da87771(t *testing.T) {
	dir := c.v0.TempDir()
	path := filepath.Join(dir, "sample.go")
	if err := os.WriteFile(path, []byte("package sample\n\n// comment\n"), 0o644); err != nil {
		c.v0.
			Fatal(err)
	}
	if err := ensureNoGoComments(dir); err == nil || !strings.Contains(err.Error(), "Go comments") {
		c.v0.
			Fatalf("expected Go comment rejection, got %v", err)
	}
}

type reassayLitc82cfecbCapture struct {
	v0 *testing.T
}

func (c *reassayLitc82cfecbCapture) reassayLitc82cfecb(t *testing.T) {
	dir := c.v0.TempDir()
	path := filepath.Join(dir, "sample.py")
	if err := os.WriteFile(path, []byte("value = \"\\u4e2d\"\n"), 0o644); err != nil {
		c.v0.
			Fatal(err)
	}
	if err := CheckSources(dir); err == nil || !strings.Contains(err.Error(), "Chinese") {
		c.v0.
			Fatalf("expected Chinese character rejection, got %v", err)
	}
}
