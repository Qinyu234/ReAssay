package desktop

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppURL(t *testing.T) {
	cases := []struct {
		address string
		want    string
		wantErr bool
	}{
		{"127.0.0.1:8791", "http://127.0.0.1:8791/", false},
		{"localhost:3000", "http://127.0.0.1:3000/", false},
		{"[::1]:8791", "http://[::1]:8791/", false},
		{"0.0.0.0:8791", "", true},
		{"192.168.1.8:8791", "", true},
		{"example.com:8791", "", true},
		{"127.0.0.1:0", "", true},
		{"127.0.0.1:70000", "", true},
		{"127.0.0.1", "", true},
	}
	for _, tc := range cases {
		got, err := AppURL(tc.address)
		if (err != nil) != tc.wantErr {
			t.Fatalf("AppURL(%q) error = %v, wantErr %v", tc.address, err, tc.wantErr)
		}
		if got != tc.want {
			t.Fatalf("AppURL(%q) = %q, want %q", tc.address, got, tc.want)
		}
	}
}

func TestBrowserArgs(t *testing.T) {
	got := BrowserArgs("http://127.0.0.1:8791/")
	if len(got) != 1 || got[0] != "--app=http://127.0.0.1:8791/" {
		t.Fatalf("BrowserArgs() = %q", got)
	}
}

func TestHandlerServesModules(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "app.js"), []byte("export const ready = true;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	Handler(root).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/app.js", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /app.js = %d", recorder.Code)
	}
	if !strings.Contains(recorder.Header().Get("Content-Type"), "javascript") {
		t.Fatalf("Content-Type = %q", recorder.Header().Get("Content-Type"))
	}
	if recorder.Body.String() != "export const ready = true;\n" {
		t.Fatalf("body = %q", recorder.Body.String())
	}
}

func TestRunNoBrowser(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	err := Run(ctx, Config{
		StaticDir: root,
		Addr:      "127.0.0.1:0",
		NoBrowser: true,
		Stdout:    &stdout,
		Stderr:    &stderr,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), "http://127.0.0.1:") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunBrowserFallback(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var stderr bytes.Buffer
	err := Run(ctx, Config{
		StaticDir:   root,
		Addr:        "127.0.0.1:0",
		Stdout:      &bytes.Buffer{},
		Stderr:      &stderr,
		FindBrowser: func() (string, error) { return "", errors.New("missing") },
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr.String(), "Open the URL above") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunLaunchesBrowser(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var gotPath string
	var gotArgs []string
	err := Run(ctx, Config{
		StaticDir: root,
		Addr:      "127.0.0.1:0",
		Stdout:    &bytes.Buffer{},
		Stderr:    &bytes.Buffer{},
		FindBrowser: func() (string, error) {
			return "msedge", nil
		},
		LaunchBrowser: func(path string, args []string) error {
			gotPath = path
			gotArgs = append([]string(nil), args...)
			cancel()
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "msedge" || len(gotArgs) != 1 || !strings.HasPrefix(gotArgs[0], "--app=http://127.0.0.1:") {
		t.Fatalf("launch = %q %q", gotPath, gotArgs)
	}
}

func TestRunRejectsNonLoopback(t *testing.T) {
	err := Run(context.Background(), Config{StaticDir: t.TempDir(), Addr: "0.0.0.0:0", NoBrowser: true})
	if err == nil || !strings.Contains(err.Error(), "loopback") {
		t.Fatalf("error = %v", err)
	}
}

func TestRunRequiresStaticDirectory(t *testing.T) {
	err := Run(context.Background(), Config{StaticDir: filepath.Join(t.TempDir(), "missing"), NoBrowser: true})
	if err == nil {
		t.Fatal("expected an error")
	}
}
