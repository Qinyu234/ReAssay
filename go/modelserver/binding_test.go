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
	"reassay/setup"
)

func openConfigurations(t *testing.T) (string, *configuration.Store) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "configurations.json")
	store, err := configuration.Open(path)
	if err != nil {
		t.Fatalf("开配置库：%v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return path, store
}

func createConfiguration(t *testing.T, store *configuration.Store, revision configuration.Revision) (string, configuration.Revision, string) {
	t.Helper()
	created, published, err := store.Create("测试配置", revision)
	if err != nil {
		t.Fatalf("建配置：%v", err)
	}
	digest, err := configuration.Digest(published)
	if err != nil {
		t.Fatalf("算摘要：%v", err)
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
		t.Fatalf("起 modelserver：%v", err)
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
		t.Fatalf("编请求：%v", err)
	}
	request, err := http.NewRequest(http.MethodPost, front.URL+path, strings.NewReader(string(raw)))
	if err != nil {
		t.Fatalf("拼请求：%v", err)
	}
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := front.Client().Do(request)
	if err != nil {
		t.Fatalf("发请求：%v", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("读回应：%v", err)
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
		"messages":       []any{map[string]any{"role": "user", "text": "你好"}},
		"tools":          []any{toolPayload("bash")},
	}
	response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	var got modelserver.ChatResponse
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("回应读不出来：%v（%s）", err, raw)
	}
	if got.Configuration == nil {
		t.Fatalf("回应没带 configuration：%s", raw)
	}
	if got.Configuration.ID != id || got.Configuration.Revision != revision.Revision || got.Configuration.Digest != digest {
		t.Fatalf("回显的 configuration = %+v，期望 id=%s rev=%d digest=%s", got.Configuration, id, revision.Revision, digest)
	}
	if got.ContextDigest != contextDigest {
		t.Fatalf("回显的 context_digest = %q", got.ContextDigest)
	}

	call := vendor.last()
	if call.model != "config-model" {
		t.Fatalf("厂商收到的 model = %q，期望配置里的 config-model", call.model)
	}
	if call.maxTokens != 321 {
		t.Fatalf("厂商收到的 max_tokens = %d，期望 321", call.maxTokens)
	}
	if call.temperature == nil || *call.temperature != 0.7 {
		t.Fatalf("厂商收到的 temperature = %v，期望 0.7", call.temperature)
	}
	if len(call.tools) != 1 || call.tools[0] != "bash" {
		t.Fatalf("厂商收到的工具 = %v，期望 [bash]", call.tools)
	}

	response, raw = postJSON(t, front, server.Token(), "/v1/chat", body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("回放状态码 %d：%s", response.StatusCode, raw)
	}
	var replay modelserver.ChatResponse
	if err := json.Unmarshal(raw, &replay); err != nil {
		t.Fatalf("回放读不出来：%v", err)
	}
	if !replay.Replayed {
		t.Fatal("同一请求第二次应该标成回放")
	}
	if replay.Configuration == nil || replay.Configuration.ID != id ||
		replay.Configuration.Revision != revision.Revision || replay.Configuration.Digest != digest {
		t.Fatalf("回放丢了 configuration：%+v", replay.Configuration)
	}
	if replay.ContextDigest != contextDigest {
		t.Fatalf("回放丢了 context_digest：%q", replay.ContextDigest)
	}
	if vendor.last().hits != 1 {
		t.Fatalf("回放不该再打厂商：hits=%d", vendor.last().hits)
	}

	usage, err := os.ReadFile(filepath.Join(server.Root(), "usage.jsonl"))
	if err != nil {
		t.Fatalf("读账本：%v", err)
	}
	var entry modelserver.UsageLine
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(usage))), &entry); err != nil {
		t.Fatalf("账本行读不出来：%v", err)
	}
	if entry.Configuration != id || entry.ConfigurationRevision != revision.Revision ||
		entry.ConfigurationDigest != digest || entry.ContextDigest != contextDigest {
		t.Fatalf("账本没写配置绑定：%+v", entry)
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
			"messages":      []any{map[string]any{"role": "user", "text": "你好"}},
		}
		response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
		if response.StatusCode != http.StatusConflict {
			t.Fatalf("状态码 %d，期望 409：%s", response.StatusCode, raw)
		}
		if vendor.last().hits != 0 {
			t.Fatal("摘要不符的请求不该打到厂商")
		}
	})

	t.Run("unknown configuration", func(t *testing.T) {
		vendor := newFakeVendor(t)
		path, _ := openConfigurations(t)
		server, front := newBindingServer(t, vendor, path)
		body := map[string]any{
			"id":            "req-missing-config",
			"configuration": map[string]any{"id": "configuration_missing", "revision": 0},
			"messages":      []any{map[string]any{"role": "user", "text": "你好"}},
		}
		response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
		if response.StatusCode != http.StatusNotFound {
			t.Fatalf("状态码 %d，期望 404：%s", response.StatusCode, raw)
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
				"messages":      []any{map[string]any{"role": "user", "text": "你好"}},
			}
			for key, value := range extra {
				body[key] = value
			}
			response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
			if response.StatusCode != http.StatusConflict {
				t.Fatalf("请求 %v：状态码 %d，期望 409：%s", extra, response.StatusCode, raw)
			}
		}
		if vendor.last().hits != 0 {
			t.Fatal("provider/model 不符的请求不该打到厂商")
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
				"messages":       []any{map[string]any{"role": "user", "text": "你好"}},
			}
			response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
			if response.StatusCode != http.StatusBadRequest {
				t.Fatalf("context_digest %q：状态码 %d，期望 400：%s", digest, response.StatusCode, raw)
			}
		}
		if vendor.last().hits != 0 {
			t.Fatal("坏 context_digest 不该打到厂商")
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
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	var got struct {
		Configuration *modelserver.ConfigurationBinding `json:"configuration"`
		Tools         []modelserver.Tool                `json:"tools"`
		Unavailable   []string                          `json:"unavailable"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("目录回应读不出来：%v（%s）", err, raw)
	}
	if got.Configuration == nil || got.Configuration.ID != id ||
		got.Configuration.Revision != revision.Revision || got.Configuration.Digest != digest {
		t.Fatalf("目录回显的 configuration = %+v", got.Configuration)
	}
	names := make([]string, 0, len(got.Tools))
	for _, tool := range got.Tools {
		names = append(names, tool.Name)
	}
	expected := []string{"bash", "write", "read"}
	if strings.Join(names, ",") != strings.Join(expected, ",") {
		t.Fatalf("目录工具 = %v，期望 %v（按请求顺序，且只保留 kind=tool 的组件）", names, expected)
	}
	if strings.Join(got.Unavailable, ",") != "alpha,grep,zeta" {
		t.Fatalf("unavailable = %v，期望按字典序 [alpha grep zeta]", got.Unavailable)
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
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	var got struct {
		Tools       []modelserver.Tool `json:"tools"`
		Unavailable []string           `json:"unavailable"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("目录回应读不出来：%v", err)
	}
	if got.Tools == nil || len(got.Tools) != 0 {
		t.Fatalf("没有工具组件时目录应为空数组，得到 %v", got.Tools)
	}
	if got.Unavailable == nil || len(got.Unavailable) != 0 {
		t.Fatalf("没有工具组件时 unavailable 应为空数组，得到 %v", got.Unavailable)
	}

	response, raw = postJSON(t, front, server.Token(), "/v1/chat", map[string]any{
		"id":            modelserver.NewRequestID(),
		"configuration": map[string]any{"id": id, "revision": revision.Revision, "digest": digest},
		"messages":      []any{map[string]any{"role": "user", "text": "你好"}},
		"tools":         []any{toolPayload("bash")},
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("没有工具组件时聊天状态码 %d：%s", response.StatusCode, raw)
	}
	if tools := vendor.last().tools; len(tools) != 0 {
		t.Fatalf("没有工具组件时聊天不该带工具，得到 %v", tools)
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
		t.Fatalf("状态码 %d，期望 400：%s", response.StatusCode, raw)
	}
	if response, _ := postJSON(t, front, "", "/v1/catalog", map[string]any{}); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("不带令牌：状态码 %d，期望 401", response.StatusCode)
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
		"messages":      []any{map[string]any{"role": "user", "text": "你好"}},
		"tools":         []any{toolPayload("bash"), toolPayload("read")},
	}
	response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	tools := vendor.last().tools
	if len(tools) != 1 || tools[0] != "bash" {
		t.Fatalf("厂商收到的工具 = %v，期望只有配置里的 [bash]", tools)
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
		"messages":      []any{map[string]any{"role": "user", "text": "你好"}},
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	if vendor.last().temperature != nil {
		t.Fatalf("配置里 temperature=0 时不该当作显式值传给厂商：%v", *vendor.last().temperature)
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
		"messages":       []any{map[string]any{"role": "user", "text": "你好"}},
	})
	if response.StatusCode != http.StatusBadGateway {
		t.Fatalf("状态码 %d，期望 502：%s", response.StatusCode, raw)
	}
	usage, err := os.ReadFile(filepath.Join(server.Root(), "usage.jsonl"))
	if err != nil {
		t.Fatalf("读账本：%v", err)
	}
	var entry modelserver.UsageLine
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(usage))), &entry); err != nil {
		t.Fatalf("账本行读不出来：%v", err)
	}
	if entry.Error == "" {
		t.Fatal("失败行没写错误")
	}
	if entry.Configuration != id || entry.ConfigurationRevision != revision.Revision ||
		entry.ConfigurationDigest != digest || entry.ContextDigest != contextDigest {
		t.Fatalf("失败行没写配置绑定：%+v", entry)
	}
}

func TestSetupDirectoryProvidesBYOKKey(t *testing.T) {
	vendor := newFakeVendor(t)
	setupDir := t.TempDir()
	setupStore, err := setup.Open(setupDir)
	if err != nil {
		t.Fatalf("开 setup：%v", err)
	}
	if _, err := setupStore.Register(setup.Profile{Workspace: t.TempDir()}); err != nil {
		t.Fatalf("注册：%v", err)
	}
	if _, err := setupStore.SetProvider(setup.Provider{Vendor: vendor.URL(), Model: "fake-1"}, "sk-byok"); err != nil {
		t.Fatalf("存密钥：%v", err)
	}

	root := t.TempDir()
	server, err := modelserver.New(modelserver.Config{
		Root:               root,
		ConfigurationsPath: filepath.Join(root, "configurations.json"),
		SetupDir:           setupDir,
		Seats:              2,
	})
	if err != nil {
		t.Fatalf("起 modelserver：%v", err)
	}
	t.Cleanup(func() { _ = server.Close() })
	front := httptest.NewServer(server.Handler())
	t.Cleanup(front.Close)

	response, raw := postJSON(t, front, server.Token(), "/v1/chat", map[string]any{
		"id":       "req-byok",
		"provider": vendor.URL(),
		"model":    "fake-1",
		"messages": []any{map[string]any{"role": "user", "text": "你好"}},
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	if got := vendor.last().auth; got != "Bearer sk-byok" {
		t.Fatalf("Authorization = %q，期望 Bearer sk-byok", got)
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
		t.Fatalf("开第二个配置库：%v", err)
	}
	t.Cleanup(func() { _ = other.Close() })
	_, published, err := other.Publish(id, 1, "测试配置", configuration.Revision{
		Provider: vendor.URL(),
		Model:    "config-model-v2",
	})
	if err != nil {
		t.Fatalf("发布 revision 2：%v", err)
	}
	digest, err := configuration.Digest(published)
	if err != nil {
		t.Fatalf("算摘要：%v", err)
	}

	body := map[string]any{
		"id":            modelserver.NewRequestID(),
		"configuration": map[string]any{"id": id, "revision": 2, "digest": digest},
		"messages":      []any{map[string]any{"role": "user", "text": "你好"}},
	}
	response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d，期望 200：%s", response.StatusCode, raw)
	}
	var got modelserver.ChatResponse
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("回应读不出来：%v（%s）", err, raw)
	}
	if got.Configuration == nil || got.Configuration.ID != id ||
		got.Configuration.Revision != 2 || got.Configuration.Digest != digest {
		t.Fatalf("回显的 configuration = %+v，期望 revision 2", got.Configuration)
	}
	if vendor.last().model != "config-model-v2" {
		t.Fatalf("厂商收到的 model = %q，期望新修订的 config-model-v2", vendor.last().model)
	}
}

func TestConfigurationsPathDefaultsNextToRoot(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "modelserver")
	server, err := modelserver.New(modelserver.Config{Root: root})
	if err != nil {
		t.Fatalf("起 modelserver：%v", err)
	}
	t.Cleanup(func() { _ = server.Close() })
	path := filepath.Join(base, "configurations.json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("默认配置库不在 %s：%v", path, err)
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
				t.Fatalf("目录状态码 %d：%s", response.StatusCode, raw)
			}
			var catalog struct {
				Tools       []modelserver.Tool `json:"tools"`
				Unavailable []string           `json:"unavailable"`
			}
			if err := json.Unmarshal(raw, &catalog); err != nil {
				t.Fatalf("目录回应读不出来：%v（%s）", err, raw)
			}
			names := make([]string, 0, len(catalog.Tools))
			for _, tool := range catalog.Tools {
				names = append(names, tool.Name)
			}
			if strings.Join(names, ",") != "bash,read" {
				t.Fatalf("人格绑定的目录工具 = %v，期望 [bash read]", names)
			}
			if catalog.Unavailable == nil || len(catalog.Unavailable) != 0 {
				t.Fatalf("人格绑定不该报告 unavailable：%v", catalog.Unavailable)
			}

			response, raw = postJSON(t, front, server.Token(), "/v1/chat", map[string]any{
				"id":            modelserver.NewRequestID(),
				"configuration": configurationPayload,
				"messages":      []any{map[string]any{"role": "user", "text": "你好"}},
				"tools":         []any{toolPayload("bash"), toolPayload("read")},
			})
			if response.StatusCode != http.StatusOK {
				t.Fatalf("聊天状态码 %d：%s", response.StatusCode, raw)
			}
			if tools := vendor.last().tools; strings.Join(tools, ",") != "bash,read" {
				t.Fatalf("人格绑定的聊天工具 = %v，期望 [bash read]", tools)
			}
		})
	}
}
