package localtoken_test

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"reassay/localtoken"
)

func TestEnsureCreatesAndReuses(t *testing.T) {
	root := t.TempDir()
	first, err := localtoken.Ensure(root)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	if len(first) != 64 {
		t.Fatalf("token length %d, want 64 hex characters", len(first))
	}
	info, err := os.Stat(filepath.Join(root, "token"))
	if err != nil {
		t.Fatalf("stat token file: %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("token permissions %o, want owner-only read/write", info.Mode().Perm())
	}

	second, err := localtoken.Ensure(root)
	if err != nil {
		t.Fatalf("get token again: %v", err)
	}
	if second != first {
		t.Fatalf("restart changed the token: %s -> %s", first, second)
	}
}

func TestEnsureRegeneratesWhenEmpty(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "token"), []byte("  \n"), 0o600); err != nil {
		t.Fatalf("create empty token: %v", err)
	}
	token, err := localtoken.Ensure(root)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	if strings.TrimSpace(token) == "" {
		t.Fatal("the empty file was treated as a token")
	}
}

func TestCheck(t *testing.T) {
	token := "abc123"
	cases := []struct {
		header string
		want   bool
	}{
		{"Bearer abc123", true},
		{"Bearer  abc123 ", true},
		{"Bearer abc124", false},
		{"Bearer ", false},
		{"abc123", false},
		{"bearer abc123", false},
		{"", false},
	}
	for _, c := range cases {
		request := httptest.NewRequest("GET", "/", nil)
		if c.header != "" {
			request.Header.Set("Authorization", c.header)
		}
		if got := localtoken.Check(request, token); got != c.want {
			t.Fatalf("Check(%q) = %v, want %v", c.header, got, c.want)
		}
	}
}
