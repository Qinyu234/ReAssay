package desktop

import (
	"context"
	"path/filepath"
	"testing"
)

func TestRunRequiresStaticDirectory(t *testing.T) {
	err := Run(context.Background(), Config{StaticDir: filepath.Join(t.TempDir(), "missing"), NoBrowser: true})
	if err == nil {
		t.Fatal("expected an error")
	}
}
