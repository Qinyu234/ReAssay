package world

import (
	"strings"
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
		t.Run(value, func(t *testing.T) {
			t.Setenv("REASSAY_MAX_FILES", value)
			got, err := MaxFiles()
			if err == nil {
				t.Fatalf("REASSAY_MAX_FILES=%q was accepted, limit = %d", value, got)
			}
			if !strings.Contains(err.Error(), "REASSAY_MAX_FILES") {
				t.Fatalf("error does not name the environment variable: %v", err)
			}
			if !strings.Contains(err.Error(), "positive integer") {
				t.Fatalf("error does not describe what a valid value looks like: %v", err)
			}
		})
	}
}
