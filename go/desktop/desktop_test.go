package desktop_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v2/pkg/assetserver"
	assetoptions "github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"reassay/host"
	"reassay/web"
)

func TestWailsAssetServerRoutesAPIAndAssets(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatalf("写测试文件：%v", err)
	}
	server, err := host.Open(host.Config{Root: root, DB: filepath.Join(t.TempDir(), "test.db")})
	if err != nil {
		t.Fatalf("host.Open：%v", err)
	}
	defer server.Close()

	handler, err := assetserver.NewAssetHandler(assetoptions.Options{
		Assets:  web.FS,
		Handler: server.Handler(),
	}, nil)
	if err != nil {
		t.Fatalf("NewAssetHandler：%v", err)
	}

	cases := []struct {
		path   string
		status int
		json   bool
	}{
		{"/api/workspace", http.StatusOK, true},
		{"/api/references?path=a.txt", http.StatusOK, true},
		{"/api/setup", http.StatusOK, true},
		{"/", http.StatusOK, false},
		{"/api/missing", http.StatusNotFound, false},
	}
	for _, tc := range cases {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if recorder.Code != tc.status {
			t.Fatalf("GET %s = %d，想要 %d；body=%.160s", tc.path, recorder.Code, tc.status, recorder.Body.String())
		}
		if tc.json {
			if contentType := recorder.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
				t.Fatalf("GET %s Content-Type = %q，想要 JSON", tc.path, contentType)
			}
		}
	}
}
