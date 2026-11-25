package world

import (
	"strings"
	"testing"
)

type reassayLit1e1f798dCapture struct {
	v0 string
}

func (__liftctx *reassayLit1e1f798dCapture) reassayLit1e1f798d(t *testing.T) {
	t.Setenv("REASSAY_MAX_FILES", __liftctx.v0)
	got, err := MaxFiles()
	if err == nil {
		t.Fatalf("REASSAY_MAX_FILES=%q was accepted, limit = %d", __liftctx.v0, got)
	}
	if !strings.Contains(err.Error(), "REASSAY_MAX_FILES") {
		t.Fatalf("error does not name the environment variable: %v", err)
	}
	if !strings.Contains(err.Error(), "positive integer") {
		t.Fatalf("error does not describe what a valid value looks like: %v", err)
	}
}
