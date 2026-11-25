package modelserver_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reassay/configuration"
	"reassay/modelserver"
	"strings"
	"testing"
)

func TestConfigurationsPathDefaultsNextToRoot(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "modelserver")
	server, err := modelserver.New(modelserver.Config{Root: root})
	if err != nil {
		t.Fatalf("start modelserver: %v", err)
	}
	t.Cleanup(func() {
		_ = server.Close()
	})
	path := filepath.Join(base, "configurations.json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the default config store is not at %s: %v", path, err)
	}
}
func TestPersonaBindingKeepsRequestTools(t *testing.T) {
	cases := []struct {
		name     string
		revision configuration.Revision
	}{{name: "persona field", revision: configuration.Revision{Persona: "review"}},
		{name: "persona component",
			revision: configuration.Revision{Components: []configuration.Component{{Kind: "persona",
				ID: "review"}}}}, {name: "skill component",
			revision: configuration.Revision{Components: []configuration.Component{{Kind: "skill", ID: "read"}}}}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			vendor := newFakeVendor(t)
			path, store := openConfigurations(t)
			tc.revision.Provider = vendor.URL()
			tc.revision.Model = "config-model"
			id, revision, digest := createConfiguration(t, store, tc.revision)
			server, front := newBindingServer(t, vendor, path)
			configurationPayload := map[string]any{"id": id, "revision": revision.Revision, "digest": digest}
			response, raw := postJSON(t, front, server.Token(),
				"/v1/catalog", map[string]any{"configuration": configurationPayload,
					"tools": []any{toolPayload("bash"), toolPayload("read")}})
			if response.StatusCode != http.StatusOK {
				t.Fatalf("catalog status code %d: %s", response.StatusCode, raw)
			}
			var catalog struct {
				Tools       []modelserver.Tool `json:"tools"`
				Unavailable []string           `json:"unavailable"`
			}
			if err := json.Unmarshal(raw, &catalog); err != nil {
				t.Fatalf("cannot decode the catalog response: %v (%s)", err, raw)
			}
			names := make([]string, 0, len(catalog.Tools))
			for _, tool := range catalog.Tools {
				names = append(names, tool.Name)
			}
			if strings.Join(names, ",") != "bash,read" {
				t.Fatalf("persona-bound catalog tools = %v, want [bash read]", names)
			}
			if catalog.Unavailable == nil || len(catalog.Unavailable) != 0 {
				t.Fatalf("a persona binding should not report unavailable: %v", catalog.Unavailable)
			}
			response, raw = postJSON(t, front, server.Token(), "/v1/chat",
				map[string]any{"id": modelserver.NewRequestID(),
					"configuration": configurationPayload,
					"messages":      []any{map[string]any{"role": "user", "text": "hello"}},
					"tools":         []any{toolPayload("bash"), toolPayload("read")}})
			if response.StatusCode != http.StatusOK {
				t.Fatalf("chat status code %d: %s", response.StatusCode, raw)
			}
			if tools := vendor.last().tools; strings.Join(tools, ",") != "bash,read" {
				t.Fatalf("persona-bound chat tools = %v, want [bash read]", tools)
			}
		})
	}
}
