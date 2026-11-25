package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkspaceAndFile(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "LICENSE"), []byte("license\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".git", "secret"), []byte("hidden\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	handler, err := NewHandler(root, http.NotFoundHandler())
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/workspace", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("workspace status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var workspace workspaceResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &workspace); err != nil {
		t.Fatal(err)
	}
	if workspace.Mode != "read-only" || workspace.ActivePath != "LICENSE" {
		t.Fatalf("workspace = %+v", workspace)
	}
	paths := make(map[string]bool)
	for _, entry := range workspace.Tree {
		paths[entry.Path] = true
	}
	if !paths["src"] || !paths["src/main.go"] || paths[".git"] || paths[".git/secret"] {
		t.Fatalf("tree = %+v", workspace.Tree)
	}

	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/file?path=src%2Fmain.go", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("file status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var file fileResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &file); err != nil {
		t.Fatal(err)
	}
	if file.Path != "src/main.go" || file.Language != "Go" || file.Content != "package main\n" {
		t.Fatalf("file = %+v", file)
	}
}

func TestFileRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(filepath.Dir(root), "outside.txt")
	if err := os.WriteFile(outside, []byte("outside\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(outside)
	handler, err := NewHandler(root, http.NotFoundHandler())
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"../outside.txt", outside, "."} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/file?path="+url.QueryEscape(path), nil))
		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("path %q status = %d", path, recorder.Code)
		}
	}
}

func TestFileRejectsSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outsideDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(outsideDir, "secret.txt"), []byte("secret\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideDir, filepath.Join(root, "link")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	handler, err := NewHandler(root, http.NotFoundHandler())
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/file?path=link%2Fsecret.txt", nil))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestMutationsAreRejected(t *testing.T) {
	handler, err := NewHandler(t.TempDir(), http.NotFoundHandler())
	if err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(method, "/api/workspace", strings.NewReader("{}")))
		if recorder.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s status = %d", method, recorder.Code)
		}
		if recorder.Header().Get("Allow") != "GET, HEAD" {
			t.Fatalf("%s Allow = %q", method, recorder.Header().Get("Allow"))
		}
		if !strings.Contains(recorder.Body.String(), "not available") {
			t.Fatalf("%s body = %s", method, recorder.Body.String())
		}
	}
}

func TestReadOnlyPrototypeData(t *testing.T) {
	handler, err := NewHandler(t.TempDir(), http.NotFoundHandler())
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/health", "/api/brief", "/api/assay"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d", path, recorder.Code)
		}
		if !strings.Contains(recorder.Header().Get("Content-Type"), "application/json") {
			t.Fatalf("GET %s content type = %q", path, recorder.Header().Get("Content-Type"))
		}
	}
	assay := sampleAssay()
	if !assay.Locked || assay.Mode != "read-only" {
		t.Fatalf("prototype data is not locked: %+v", assay)
	}
}

func TestUnknownAPIRoute(t *testing.T) {
	handler, err := NewHandler(t.TempDir(), http.NotFoundHandler())
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/missing", nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d", recorder.Code)
	}
}

func TestStaticFallthrough(t *testing.T) {
	handler, err := NewHandler(t.TempDir(), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/app.js", nil))
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d", recorder.Code)
	}
}

func TestLanguage(t *testing.T) {
	cases := map[string]string{".go": "Go", ".JS": "JavaScript", ".css": "CSS", ".unknown": "Plain text"}
	for extension, want := range cases {
		if got := language(extension); got != want {
			t.Fatalf("language(%q) = %q, want %q", extension, got, want)
		}
	}
}

func TestNewHandlerRejectsInvalidRoot(t *testing.T) {
	if _, err := NewHandler("", http.NotFoundHandler()); err == nil {
		t.Fatal("expected empty root error")
	}
	file := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewHandler(file, http.NotFoundHandler()); err == nil {
		t.Fatal("expected file root error")
	}
}
