package modelserver_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reassay/configuration"
	"reassay/llm"
	"reassay/modelserver"
)

func openConfigurations(t *testing.T) (string, *configuration.Store) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "configurations.json")
	store, err := configuration.Open(path)
	if err != nil {
		t.Fatalf("open config store: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return path, store
}

func createConfiguration(t *testing.T, store *configuration.Store, revision configuration.Revision) (string, configuration.Revision, string) {
	t.Helper()
	created, published, err := store.Create("test configuration", revision)
	if err != nil {
		t.Fatalf("create configuration: %v", err)
	}
	digest, err := configuration.Digest(published)
	if err != nil {
		t.Fatalf("compute digest: %v", err)
	}
	return created.ID, published, digest
}

func newBindingServer(t *testing.T, vendor *fakeVendor, configurationsPath string) (*modelserver.Server, *httptest.Server) {
	t.Helper()
	root := t.TempDir()
	server, err := modelserver.New(modelserver.Config{
		Root:               root,
		ConfigurationsPath: configurationsPath,
		Client: &llm.Client{
			HTTP: vendor.srv.Client(),
			Key:  func(string) (string, error) { return "test-key", nil },
		},
		Seats: 2,
	})
	if err != nil {
		t.Fatalf("start modelserver: %v", err)
	}
	t.Cleanup(func() { _ = server.Close() })
	front := httptest.NewServer(server.Handler())
	t.Cleanup(front.Close)
	return server, front
}

func postJSON(t *testing.T, front *httptest.Server, token, path string, payload any) (*http.Response, []byte) {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("encode request: %v", err)
	}
	request, err := http.NewRequest(http.MethodPost, front.URL+path, strings.NewReader(string(raw)))
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := front.Client().Do(request)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	return response, body
}

func toolPayload(name string) map[string]any {
	return map[string]any{"name": name, "description": name + " tool", "parameters": map[string]any{}}
}

func TestConfigurationBindingFillsAndEchoes(t *testing.T) {
	vendor := newFakeVendor(t)
	path, store := openConfigurations(t)
	id, revision, digest := createConfiguration(t, store, configuration.Revision{
		Provider:   vendor.URL(),
		Model:      "config-model",
		Components: []configuration.Component{{Kind: "tool", ID: "bash"}},
		Params:     configuration.Params{Temperature: 0.7, MaxOutput: 321},
	})
	server, front := newBindingServer(t, vendor, path)
	contextDigest := strings.Repeat("ab", 32)

	body := map[string]any{
		"id":             "req-binding-1",
		"configuration":  map[string]any{"id": id, "revision": revision.Revision, "digest": digest},
		"context_digest": contextDigest,
		"messages":       []any{map[string]any{"role": "user", "text": "hello"}},
		"tools":          []any{toolPayload("bash")},
	}
	response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	var got modelserver.ChatResponse
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("cannot decode the response: %v (%s)", err, raw)
	}
	if got.Configuration == nil {
		t.Fatalf("the response did not include configuration: %s", raw)
	}
	if got.Configuration.ID != id || got.Configuration.Revision != revision.Revision || got.Configuration.Digest != digest {
		t.Fatalf("echoed configuration = %+v, want id=%s rev=%d digest=%s", got.Configuration, id, revision.Revision, digest)
	}
	if got.ContextDigest != contextDigest {
		t.Fatalf("echoed context_digest = %q", got.ContextDigest)
	}

	call := vendor.last()
	if call.model != "config-model" {
		t.Fatalf("vendor received model = %q, want config-model from the configuration", call.model)
	}
	if call.maxTokens != 321 {
		t.Fatalf("vendor received max_tokens = %d, want 321", call.maxTokens)
	}
	if call.temperature == nil || *call.temperature != 0.7 {
		t.Fatalf("vendor received temperature = %v, want 0.7", call.temperature)
	}
	if len(call.tools) != 1 || call.tools[0] != "bash" {
		t.Fatalf("vendor received tools = %v, want [bash]", call.tools)
	}

	response, raw = postJSON(t, front, server.Token(), "/v1/chat", body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("replay status code %d: %s", response.StatusCode, raw)
	}
	var replay modelserver.ChatResponse
	if err := json.Unmarshal(raw, &replay); err != nil {
		t.Fatalf("cannot decode the replay: %v", err)
	}
	if !replay.Replayed {
		t.Fatal("the second identical request should be marked as a replay")
	}
	if replay.Configuration == nil || replay.Configuration.ID != id ||
		replay.Configuration.Revision != revision.Revision || replay.Configuration.Digest != digest {
		t.Fatalf("the replay lost configuration: %+v", replay.Configuration)
	}
	if replay.ContextDigest != contextDigest {
		t.Fatalf("the replay lost context_digest: %q", replay.ContextDigest)
	}
	if vendor.last().hits != 1 {
		t.Fatalf("a replay should not hit the vendor again: hits=%d", vendor.last().hits)
	}

	usage, err := os.ReadFile(filepath.Join(server.Root(), "usage.jsonl"))
	if err != nil {
		t.Fatalf("read ledger: %v", err)
	}
	var entry modelserver.UsageLine
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(usage))), &entry); err != nil {
		t.Fatalf("cannot decode the ledger entry: %v", err)
	}
	if entry.Configuration != id || entry.ConfigurationRevision != revision.Revision ||
		entry.ConfigurationDigest != digest || entry.ContextDigest != contextDigest {
		t.Fatalf("the ledger did not record the configuration binding: %+v", entry)
	}
}

func TestConfigurationBindingErrors(t *testing.T) {
	t.Run("digest mismatch", func(t *testing.T) {
		vendor := newFakeVendor(t)
		path, store := openConfigurations(t)
		id, revision, _ := createConfiguration(t, store, configuration.Revision{Provider: vendor.URL(), Model: "config-model"})
		server, front := newBindingServer(t, vendor, path)
		body := map[string]any{
			"id":            "req-digest-mismatch",
			"configuration": map[string]any{"id": id, "revision": revision.Revision, "digest": strings.Repeat("0", 64)},
			"messages":      []any{map[string]any{"role": "user", "text": "hello"}},
		}
		response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
		if response.StatusCode != http.StatusConflict {
			t.Fatalf("status code %d, want 409: %s", response.StatusCode, raw)
		}
		if vendor.last().hits != 0 {
			t.Fatal("requests with a mismatched digest should not reach the vendor")
		}
	})

	t.Run("unknown configuration", func(t *testing.T) {
		vendor := newFakeVendor(t)
		path, _ := openConfigurations(t)
		server, front := newBindingServer(t, vendor, path)
		body := map[string]any{
			"id":            "req-missing-config",
			"configuration": map[string]any{"id": "configuration_missing", "revision": 0},
			"messages":      []any{map[string]any{"role": "user", "text": "hello"}},
		}
		response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
		if response.StatusCode != http.StatusNotFound {
			t.Fatalf("status code %d, want 404: %s", response.StatusCode, raw)
		}
	})

	t.Run("provider or model mismatch", func(t *testing.T) {
		vendor := newFakeVendor(t)
		path, store := openConfigurations(t)
		id, revision, digest := createConfiguration(t, store, configuration.Revision{Provider: vendor.URL(), Model: "config-model"})
		server, front := newBindingServer(t, vendor, path)
		for _, extra := range []map[string]any{
			{"provider": "https://example.invalid/v1"},
			{"model": "other-model"},
		} {
			body := map[string]any{
				"id":            modelserver.NewRequestID(),
				"configuration": map[string]any{"id": id, "revision": revision.Revision, "digest": digest},
				"messages":      []any{map[string]any{"role": "user", "text": "hello"}},
			}
			for key, value := range extra {
				body[key] = value
			}
			response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
			if response.StatusCode != http.StatusConflict {
				t.Fatalf("request %v: status code %d, want 409: %s", extra, response.StatusCode, raw)
			}
		}
		if vendor.last().hits != 0 {
			t.Fatal("requests with a mismatched provider/model should not reach the vendor")
		}
	})

	t.Run("bad context digest", func(t *testing.T) {
		vendor := newFakeVendor(t)
		path, _ := openConfigurations(t)
		server, front := newBindingServer(t, vendor, path)
		for _, digest := range []string{"abc", strings.Repeat("A", 64), strings.Repeat("g", 64)} {
			body := map[string]any{
				"id":             modelserver.NewRequestID(),
				"provider":       vendor.URL(),
				"model":          "fake-1",
				"context_digest": digest,
				"messages":       []any{map[string]any{"role": "user", "text": "hello"}},
			}
			response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
			if response.StatusCode != http.StatusBadRequest {
				t.Fatalf("context_digest %q: status code %d, want 400: %s", digest, response.StatusCode, raw)
			}
		}
		if vendor.last().hits != 0 {
			t.Fatal("a bad context_digest should not reach the vendor")
		}
	})
}

func TestCatalogFiltersToolsInRequestOrder(t *testing.T) {
	vendor := newFakeVendor(t)
	path, store := openConfigurations(t)
	id, revision, digest := createConfiguration(t, store, configuration.Revision{
		Provider: vendor.URL(),
		Model:    "config-model",
		Components: []configuration.Component{
			{Kind: "tool", ID: "write"},
			{Kind: "tool", ID: "bash"},
			{Kind: "mcp", ID: "webfetch"},
			{Kind: "tool", ID: "read"},
			{Kind: "tool", ID: "grep"},
			{Kind: "tool", ID: "zeta"},
			{Kind: "tool", ID: "alpha"},
		},
	})
	server, front := newBindingServer(t, vendor, path)
	body := map[string]any{
		"configuration": map[string]any{"id": id, "revision": revision.Revision, "digest": digest},
		"tools": []any{
			toolPayload("bash"),
			toolPayload("webfetch"),
			toolPayload("write"),
			toolPayload("other"),
			toolPayload("read"),
		},
	}
	response, raw := postJSON(t, front, server.Token(), "/v1/catalog", body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	var got struct {
		Configuration *modelserver.ConfigurationBinding `json:"configuration"`
		Tools         []modelserver.Tool                `json:"tools"`
		Unavailable   []string                          `json:"unavailable"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("cannot decode the catalog response: %v (%s)", err, raw)
	}
	if got.Configuration == nil || got.Configuration.ID != id ||
		got.Configuration.Revision != revision.Revision || got.Configuration.Digest != digest {
		t.Fatalf("the catalog response echoed configuration = %+v", got.Configuration)
	}
	names := make([]string, 0, len(got.Tools))
	for _, tool := range got.Tools {
		names = append(names, tool.Name)
	}
	expected := []string{"bash", "write", "read"}
	if strings.Join(names, ",") != strings.Join(expected, ",") {
		t.Fatalf("catalog tools = %v, want %v (in request order, keeping only components with kind=tool)", names, expected)
	}
	if strings.Join(got.Unavailable, ",") != "alpha,grep,zeta" {
		t.Fatalf("unavailable = %v, want sorted order [alpha grep zeta]", got.Unavailable)
	}
}

func TestCatalogWithoutToolComponentsIsEmpty(t *testing.T) {
	vendor := newFakeVendor(t)
	path, store := openConfigurations(t)
	id, revision, digest := createConfiguration(t, store, configuration.Revision{Provider: vendor.URL(), Model: "config-model"})
	server, front := newBindingServer(t, vendor, path)
	body := map[string]any{
		"configuration": map[string]any{"id": id, "revision": revision.Revision, "digest": digest},
		"tools":         []any{toolPayload("bash")},
	}
	response, raw := postJSON(t, front, server.Token(), "/v1/catalog", body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	var got struct {
		Tools       []modelserver.Tool `json:"tools"`
		Unavailable []string           `json:"unavailable"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("cannot decode the catalog response: %v", err)
	}
	if got.Tools == nil || len(got.Tools) != 0 {
		t.Fatalf("the catalog should be an empty array when there are no tool components, got %v", got.Tools)
	}
	if got.Unavailable == nil || len(got.Unavailable) != 0 {
		t.Fatalf("unavailable should be an empty array when there are no tool components, got %v", got.Unavailable)
	}

	response, raw = postJSON(t, front, server.Token(), "/v1/chat", map[string]any{
		"id":            modelserver.NewRequestID(),
		"configuration": map[string]any{"id": id, "revision": revision.Revision, "digest": digest},
		"messages":      []any{map[string]any{"role": "user", "text": "hello"}},
		"tools":         []any{toolPayload("bash")},
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("chat status code without tool components %d: %s", response.StatusCode, raw)
	}
	if tools := vendor.last().tools; len(tools) != 0 {
		t.Fatalf("chat should not carry tools when there are no tool components, got %v", tools)
	}
}

func TestCatalogRequiresConfiguration(t *testing.T) {
	vendor := newFakeVendor(t)
	path, _ := openConfigurations(t)
	server, front := newBindingServer(t, vendor, path)
	response, raw := postJSON(t, front, server.Token(), "/v1/catalog", map[string]any{
		"tools": []any{toolPayload("bash")},
	})
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("status code %d, want 400: %s", response.StatusCode, raw)
	}
	if response, _ := postJSON(t, front, "", "/v1/catalog", map[string]any{}); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("without a token: status code %d, want 401", response.StatusCode)
	}
}

func TestChatDropsToolsOutsideConfiguration(t *testing.T) {
	vendor := newFakeVendor(t)
	path, store := openConfigurations(t)
	id, revision, digest := createConfiguration(t, store, configuration.Revision{
		Provider:   vendor.URL(),
		Model:      "config-model",
		Components: []configuration.Component{{Kind: "tool", ID: "bash"}},
	})
	server, front := newBindingServer(t, vendor, path)
	body := map[string]any{
		"id":            "req-tool-filter",
		"configuration": map[string]any{"id": id, "revision": revision.Revision, "digest": digest},
		"messages":      []any{map[string]any{"role": "user", "text": "hello"}},
		"tools":         []any{toolPayload("bash"), toolPayload("read")},
	}
	response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	tools := vendor.last().tools
	if len(tools) != 1 || tools[0] != "bash" {
		t.Fatalf("vendor received tools = %v, want only [bash] from the configuration", tools)
	}
}

func TestConfigurationTemperatureZeroStaysUnspecified(t *testing.T) {
	vendor := newFakeVendor(t)
	path, store := openConfigurations(t)
	id, revision, digest := createConfiguration(t, store, configuration.Revision{
		Provider: vendor.URL(),
		Model:    "config-model",
		Params:   configuration.Params{Temperature: 0},
	})
	server, front := newBindingServer(t, vendor, path)
	response, raw := postJSON(t, front, server.Token(), "/v1/chat", map[string]any{
		"id":            "req-zero-temperature",
		"configuration": map[string]any{"id": id, "revision": revision.Revision, "digest": digest},
		"messages":      []any{map[string]any{"role": "user", "text": "hello"}},
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	if vendor.last().temperature != nil {
		t.Fatalf("temperature=0 in the configuration should not be passed to the vendor as an explicit value: %v", *vendor.last().temperature)
	}
}

func TestFailedCallRecordsBindingInUsage(t *testing.T) {
	vendor := newFakeVendor(t)
	vendor.mu.Lock()
	vendor.failFirst = 1
	vendor.mu.Unlock()
	path, store := openConfigurations(t)
	id, revision, digest := createConfiguration(t, store, configuration.Revision{
		Provider: vendor.URL(),
		Model:    "config-model",
		Params:   configuration.Params{MaxOutput: 128},
	})
	server, front := newBindingServer(t, vendor, path)
	contextDigest := strings.Repeat("cd", 32)
	response, raw := postJSON(t, front, server.Token(), "/v1/chat", map[string]any{
		"id":             "req-failed-binding",
		"configuration":  map[string]any{"id": id, "revision": revision.Revision, "digest": digest},
		"context_digest": contextDigest,
		"messages":       []any{map[string]any{"role": "user", "text": "hello"}},
	})
	if response.StatusCode != http.StatusBadGateway {
		t.Fatalf("status code %d, want 502: %s", response.StatusCode, raw)
	}
	usage, err := os.ReadFile(filepath.Join(server.Root(), "usage.jsonl"))
	if err != nil {
		t.Fatalf("read ledger: %v", err)
	}
	var entry modelserver.UsageLine
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(usage))), &entry); err != nil {
		t.Fatalf("cannot decode the ledger entry: %v", err)
	}
	if entry.Error == "" {
		t.Fatal("the failure row did not record an error")
	}
	if entry.Configuration != id || entry.ConfigurationRevision != revision.Revision ||
		entry.ConfigurationDigest != digest || entry.ContextDigest != contextDigest {
		t.Fatalf("the failure row did not record the configuration binding: %+v", entry)
	}
}

func TestConfigurationBindingReloadsRevisionPublishedAfterStart(t *testing.T) {
	vendor := newFakeVendor(t)
	path, store := openConfigurations(t)
	id, _, _ := createConfiguration(t, store, configuration.Revision{
		Provider: vendor.URL(),
		Model:    "config-model-v1",
	})
	server, front := newBindingServer(t, vendor, path)

	other, err := configuration.Open(path)
	if err != nil {
		t.Fatalf("open second config store: %v", err)
	}
	t.Cleanup(func() { _ = other.Close() })
	_, published, err := other.Publish(id, 1, "test configuration", configuration.Revision{
		Provider: vendor.URL(),
		Model:    "config-model-v2",
	})
	if err != nil {
		t.Fatalf("publish revision 2: %v", err)
	}
	digest, err := configuration.Digest(published)
	if err != nil {
		t.Fatalf("compute digest: %v", err)
	}

	body := map[string]any{
		"id":            modelserver.NewRequestID(),
		"configuration": map[string]any{"id": id, "revision": 2, "digest": digest},
		"messages":      []any{map[string]any{"role": "user", "text": "hello"}},
	}
	response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d, want 200: %s", response.StatusCode, raw)
	}
	var got modelserver.ChatResponse
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("cannot decode the response: %v (%s)", err, raw)
	}
	if got.Configuration == nil || got.Configuration.ID != id ||
		got.Configuration.Revision != 2 || got.Configuration.Digest != digest {
		t.Fatalf("echoed configuration = %+v, want revision 2", got.Configuration)
	}
	if vendor.last().model != "config-model-v2" {
		t.Fatalf("vendor received model = %q, want config-model-v2 from the new revision", vendor.last().model)
	}
}

func TestConfigurationsPathDefaultsNextToRoot(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "modelserver")
	server, err := modelserver.New(modelserver.Config{Root: root})
	if err != nil {
		t.Fatalf("start modelserver: %v", err)
	}
	t.Cleanup(func() { _ = server.Close() })
	path := filepath.Join(base, "configurations.json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the default config store is not at %s: %v", path, err)
	}
}

func TestPersonaBindingKeepsRequestTools(t *testing.T) {
	cases := []struct {
		name     string
		revision configuration.Revision
	}{
		{
			name:     "persona field",
			revision: configuration.Revision{Persona: "review"},
		},
		{
			name: "persona component",
			revision: configuration.Revision{Components: []configuration.Component{
				{Kind: "persona", ID: "review"},
			}},
		},
		{
			name: "skill component",
			revision: configuration.Revision{Components: []configuration.Component{
				{Kind: "skill", ID: "read"},
			}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			vendor := newFakeVendor(t)
			path, store := openConfigurations(t)
			tc.revision.Provider = vendor.URL()
			tc.revision.Model = "config-model"
			id, revision, digest := createConfiguration(t, store, tc.revision)
			server, front := newBindingServer(t, vendor, path)

			configurationPayload := map[string]any{
				"id": id, "revision": revision.Revision, "digest": digest,
			}
			response, raw := postJSON(t, front, server.Token(), "/v1/catalog", map[string]any{
				"configuration": configurationPayload,
				"tools":         []any{toolPayload("bash"), toolPayload("read")},
			})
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

			response, raw = postJSON(t, front, server.Token(), "/v1/chat", map[string]any{
				"id":            modelserver.NewRequestID(),
				"configuration": configurationPayload,
				"messages":      []any{map[string]any{"role": "user", "text": "hello"}},
				"tools":         []any{toolPayload("bash"), toolPayload("read")},
			})
			if response.StatusCode != http.StatusOK {
				t.Fatalf("chat status code %d: %s", response.StatusCode, raw)
			}
			if tools := vendor.last().tools; strings.Join(tools, ",") != "bash,read" {
				t.Fatalf("persona-bound chat tools = %v, want [bash read]", tools)
			}
		})
	}
}
