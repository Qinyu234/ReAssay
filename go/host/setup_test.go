package host

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func jsonBody(t *testing.T, value any) string {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func postSetup(t *testing.T, handler http.Handler, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	req.Header.Set("X-Reassay", "1")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestSetupStatusBeforeRegister(t *testing.T) {
	server, _ := newTestServer(t)
	rec := get(t, server.Handler(), "/api/setup")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	var state map[string]any
	decodeJSON(t, rec, &state)
	if registered, _ := state["registered"].(bool); registered {
		t.Fatalf("新目录不应已注册：%v", state)
	}
	if _, ok := state["api_key"]; ok {
		t.Fatalf("状态里不能有 api_key：%v", state)
	}
}

func TestSetupProfileThenProvider(t *testing.T) {
	server, root := newTestServer(t)

	// 写端点没有 X-Reassay 必须被挡掉。
	req := httptest.NewRequest(http.MethodPost, "/api/setup/profile",
		strings.NewReader(jsonBody(t, map[string]any{"name": "me", "workspace": root})))
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("没有 X-Reassay 应 403，得到 %d", rec.Code)
	}

	rec = postSetup(t, server.Handler(), "/api/setup/profile",
		jsonBody(t, map[string]any{"name": "Alice", "owner": "alice", "project": "proj", "workspace": root}))
	if rec.Code != http.StatusOK {
		t.Fatalf("注册失败：%d %s", rec.Code, rec.Body)
	}
	var state struct {
		Registered bool `json:"registered"`
		Profile    struct {
			Name, Owner, Project, Workspace string
		} `json:"profile"`
		KeySet bool `json:"key_set"`
	}
	decodeJSON(t, rec, &state)
	if !state.Registered || state.Profile.Owner != "alice" || state.Profile.Project != "proj" || state.KeySet {
		t.Fatalf("注册结果不对：%+v", state)
	}

	rec = postSetup(t, server.Handler(), "/api/setup/provider",
		`{"vendor":"openai","model":"gpt-x","api_key":"sk-test-secret"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("保存 BYOK 失败：%d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), "sk-test-secret") {
		t.Fatalf("响应泄漏密钥：%s", rec.Body)
	}
	var byok struct {
		KeySet   bool `json:"key_set"`
		Provider struct {
			Vendor  string `json:"vendor"`
			Model   string `json:"model"`
			KeyHint string `json:"key_hint"`
		} `json:"provider"`
	}
	decodeJSON(t, rec, &byok)
	if !byok.KeySet || byok.Provider.Vendor != "openai" || byok.Provider.Model != "gpt-x" {
		t.Fatalf("BYOK 结果不对：%+v", byok)
	}
	if byok.Provider.KeyHint != "…cret" {
		t.Fatalf("KeyHint = %q", byok.Provider.KeyHint)
	}

	// check 只做格式检查，不应声称连过厂商。
	rec = postSetup(t, server.Handler(), "/api/setup/check", `{}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("check 失败：%d %s", rec.Code, rec.Body)
	}
	var check struct {
		OK     bool   `json:"ok"`
		Mode   string `json:"mode"`
		Note   string `json:"note"`
		Checks []struct {
			Name string
			OK   bool
		} `json:"checks"`
	}
	decodeJSON(t, rec, &check)
	if !check.OK || check.Mode != "format" || !strings.Contains(check.Note, "没有向厂商发请求") {
		t.Fatalf("check 不诚实/不完整：%+v", check)
	}
	if len(check.Checks) != 4 {
		t.Fatalf("checks = %d", len(check.Checks))
	}

	// 重新 GET 仍能看到 key_set，但看不到密钥。
	rec = get(t, server.Handler(), "/api/setup")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET setup：%d", rec.Code)
	}
	var raw map[string]json.RawMessage
	decodeJSON(t, rec, &raw)
	if string(raw["key_set"]) != "true" {
		t.Fatalf("key_set = %s", raw["key_set"])
	}
	if strings.Contains(rec.Body.String(), "sk-test-secret") {
		t.Fatalf("GET setup 泄漏密钥：%s", rec.Body)
	}
}

func TestSetupRejectsBadProfileAndProvider(t *testing.T) {
	server, _ := newTestServer(t)

	rec := postSetup(t, server.Handler(), "/api/setup/profile", jsonBody(t, map[string]any{"workspace": filepath.Join(t.TempDir(), "missing-dir")}))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("空 workspace 应 400，得到 %d %s", rec.Code, rec.Body)
	}
	rec = postSetup(t, server.Handler(), "/api/setup/profile", `not json`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("坏 JSON 应 400，得到 %d", rec.Code)
	}

	// 未注册就配 key：400。
	rec = postSetup(t, server.Handler(), "/api/setup/provider", `{"vendor":"openai","model":"m","api_key":"k"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("未注册配 key 应 400，得到 %d %s", rec.Code, rec.Body)
	}
}

func TestSetupProvidersCatalogue(t *testing.T) {
	server, _ := newTestServer(t)
	rec := get(t, server.Handler(), "/api/setup/providers")
	if rec.Code != http.StatusOK {
		t.Fatalf("providers：%d", rec.Code)
	}
	var body struct {
		Providers []map[string]string `json:"providers"`
	}
	decodeJSON(t, rec, &body)
	if len(body.Providers) < 4 {
		t.Fatalf("厂商太少：%+v", body.Providers)
	}
}
