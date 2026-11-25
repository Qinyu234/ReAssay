package world

import (
	"testing"
)

func TestMaxFilesDefault(t *testing.T) {
	t.Setenv("REASSAY_MAX_FILES", "")
	got, err := MaxFiles()
	if err != nil {
		t.Fatal(err)
	}
	if got != 200000 {
		t.Fatalf("default limit = %d, want 200000", got)
	}
}

func TestMaxFilesFromEnv(t *testing.T) {
	t.Setenv("REASSAY_MAX_FILES", "7")
	got, err := MaxFiles()
	if err != nil {
		t.Fatal(err)
	}
	if got != 7 {
		t.Fatalf("limit = %d, want 7", got)
	}
}

func TestMaxFilesRejectsBadValues(t *testing.T) {
	for _, value := range []string{"0", "-1", "abc", "1.5"} {
		t.Run(value, func(t *testing.T) { (&reassayLit1e1f798dCapture{v0: value}).reassayLit1e1f798d(t) })
	}
}
