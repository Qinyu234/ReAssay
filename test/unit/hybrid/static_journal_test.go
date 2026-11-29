package hybrid

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHybridStaticAssets(t *testing.T) {
	steps := []step{
		{name: "index", method: "GET", path: literalPath("/"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			if !containsText(string(res.body), hybridToken) {
				t.Errorf("index does not contain the token placeholder replacement")
			}
		}},
		{name: "index_explicit", method: "GET", path: literalPath("/index.html"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			if !containsText(string(res.body), hybridToken) {
				t.Errorf("index.html does not contain the token")
			}
		}},
		{name: "app_js", method: "GET", path: literalPath("/app.js"), wantStatus: 200},
		{name: "styles_css", method: "GET", path: literalPath("/styles.css"), wantStatus: 200},
		{name: "missing_asset", method: "GET", path: literalPath("/missing.js"), wantStatus: 404, wantCode: "not_found"},
		{name: "unknown_api", method: "GET", path: literalPath("/api/no-such-route"), wantStatus: 404, wantCode: "not_found"},
	}
	runScenario(t, "static_assets", rawA, rawB, steps)
}

func TestHybridTokenPlaceholderEscaping(t *testing.T) {
	token := `token"onload="bad()</meta><script>bad()</script>`
	factories := []struct {
		label   string
		factory factory
	}{
		{label: "A", factory: func(root string) (server, error) {
			return newTokenA(root, token)
		}},
		{label: "B", factory: func(root string) (server, error) {
			return newTokenB(root, token)
		}},
	}
	pages := make(map[string]string)
	for _, item := range factories {
		impl := newImplementation(t, item.label, item.factory)
		req := httptest.NewRequest(http.MethodGet, "/index.html", nil)
		req.Host = "localhost:8080"
		recorder := httptest.NewRecorder()
		impl.handler.ServeHTTP(recorder, req)
		if recorder.Code != http.StatusOK {
			t.Errorf("%s: index status %d", item.label, recorder.Code)
		}
		pages[item.label] = recorder.Body.String()
		if strings.Contains(pages[item.label], "__REASSAY_TOKEN__") {
			t.Errorf("%s: token placeholder was not replaced", item.label)
		}
	}
	for _, label := range []string{"A", "B"} {
		if strings.Contains(pages[label], "<script>bad()</script>") {
			t.Errorf("%s: token injection was not HTML escaped", label)
		}
		if !strings.Contains(pages[label], "&#34;") && !strings.Contains(pages[label], "&quot;") {
			t.Errorf("%s: token quotes were not HTML escaped", label)
		}
	}
}

func TestHybridJournalFailClosed(t *testing.T) {
	cases := []struct {
		label   string
		factory factory
	}{
		{label: "A", factory: rawA},
		{label: "B", factory: rawB},
	}
	for _, item := range cases {
		t.Run(item.label, func(t *testing.T) {
			root, err := os.MkdirTemp("", "hybrid-journal-")
			if err != nil {
				t.Fatalf("create temp dir: %v", err)
			}
			srv, err := item.factory(root)
			if err != nil {
				t.Fatalf("construct: %v", err)
			}
			body := requestBody(map[string]string{"name": "journal-ws", "root": root})
			req := httptest.NewRequest(http.MethodPost, "/api/workspaces", strings.NewReader(body))
			req.Host = "localhost:8080"
			req.Header.Set("Authorization", "Bearer "+hybridToken)
			recorder := httptest.NewRecorder()
			srv.Handler().ServeHTTP(recorder, req)
			if recorder.Code != http.StatusCreated {
				t.Fatalf("setup registration status %d: %s", recorder.Code, trimBody(recorder.Body.Bytes()))
			}
			if err := srv.Close(); err != nil {
				t.Fatalf("close: %v", err)
			}
			path := filepath.Join(root, ".reassay", "events.jsonl")
			data, err := os.ReadFile(path)
			if err != nil || len(data) == 0 {
				t.Fatalf("journal missing: err=%v size=%d", err, len(data))
			}
			original := append([]byte(nil), data...)
			corrupt := append(data, []byte("{truncated")...)
			if err := os.WriteFile(path, corrupt, 0o600); err != nil {
				t.Fatalf("corrupt journal: %v", err)
			}
			if _, err := item.factory(root); err == nil {
				t.Errorf("%s: startup accepted a truncated journal", item.label)
			}
			_ = os.Remove(filepath.Join(root, ".reassay", "journal.lock"))
			if item.label == "B" {
				altered := strings.Replace(string(original), `"name":"journal-ws"`, `"name":"journal-hacked"`, 1)
				if altered == string(original) {
					t.Fatal("registration payload was not found for checksum corruption")
				}
				if err := os.WriteFile(path, []byte(altered), 0o600); err != nil {
					t.Fatalf("alter journal payload: %v", err)
				}
				if _, err := item.factory(root); err == nil {
					t.Errorf("B: startup accepted a journal with a checksum mismatch")
				}
				_ = os.Remove(filepath.Join(root, ".reassay", "journal.lock"))
			}
		})
	}
}
