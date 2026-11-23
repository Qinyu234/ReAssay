package host

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type mcpCall struct {
	Path        string
	Auth        string
	ContentType string
	Body        string
}

func fakeMCP(t *testing.T) (*httptest.Server, <-chan mcpCall) {
	t.Helper()
	calls := make(chan mcpCall, 16)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		calls <- mcpCall{
			Path: r.URL.Path, Auth: r.Header.Get("Authorization"),
			ContentType: r.Header.Get("Content-Type"), Body: string(body),
		}
		if strings.HasSuffix(r.URL.Path, "/send") {
			if strings.Contains(string(body), `"killed"`) {
				w.WriteHeader(http.StatusConflict)
				io.WriteString(w, `{"error":"killed"}`)
				return
			}
			w.WriteHeader(http.StatusOK)
			io.WriteString(w, `{"status":"ok","usage":{"input":1,"output":2}}`)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/clear") {
			w.WriteHeader(http.StatusAccepted)
			io.WriteString(w, `{"cleared":true}`)
			return
		}
		if r.URL.Path == "/v1/sessions" {
			w.WriteHeader(http.StatusCreated)
			io.WriteString(w, `{"id":"sess_new"}`)
			return
		}
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"ok":true}`)
	}))
	t.Cleanup(server.Close)
	return server, calls
}

func TestProxySessionActions(t *testing.T) {
	mcp, calls := fakeMCP(t)
	server, _ := newTestServerConfig(t, Config{MCPURL: mcp.URL, MCPToken: "secret"})
	handler := server.Handler()

	rec := configurationRequest(t, handler, http.MethodPost, "/api/sessions/sess_1/compact", `{"keep_last":2}`, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("compact status = %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Body.String() != `{"ok":true}` {
		t.Errorf("compact body = %q", rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("compact Content-Type = %q", ct)
	}
	call := <-calls
	if call.Path != "/v1/sessions/sess_1/compact" {
		t.Errorf("compact path = %q", call.Path)
	}
	if call.Auth != "Bearer secret" {
		t.Errorf("compact Authorization = %q", call.Auth)
	}
	if call.ContentType != "application/json" {
		t.Errorf("compact Content-Type = %q", call.ContentType)
	}
	if call.Body != `{"keep_last":2}` {
		t.Errorf("compact body = %q", call.Body)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/sessions/sess_1/clear", `{"reason":"done"}`, true)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("clear status = %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Body.String() != `{"cleared":true}` {
		t.Errorf("clear body = %q", rec.Body.String())
	}
	call = <-calls
	if call.Path != "/v1/sessions/sess_1/clear" || call.Body != `{"reason":"done"}` {
		t.Errorf("clear call = %+v", call)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/sessions/sess_1/clear", "", true)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("空体 clear status = %d: %s", rec.Code, rec.Body.String())
	}
	call = <-calls
	if call.Body != "{}" {
		t.Errorf("空体转发 = %q，想要 {}", call.Body)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/sessions/sess_1/compact", `{}`, false)
	if rec.Code != http.StatusForbidden {
		t.Errorf("无 X-Reassay status = %d，想要 403", rec.Code)
	}
	select {
	case extra := <-calls:
		t.Errorf("无 X-Reassay 不应请求 MCP: %+v", extra)
	default:
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/sessions/bad.id/compact", `{}`, true)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("非法 session id status = %d，想要 400", rec.Code)
	}
	select {
	case extra := <-calls:
		t.Errorf("非法 id 不应请求 MCP: %+v", extra)
	default:
	}
}

func TestProxySessionCreate(t *testing.T) {
	mcp, calls := fakeMCP(t)
	server, _ := newTestServerConfig(t, Config{MCPURL: mcp.URL, MCPToken: "secret"})
	handler := server.Handler()

	rec := configurationRequest(t, handler, http.MethodPost, "/api/sessions", `{"cwd":"/work","provider":"openai"}`, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/sessions status = %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Body.String() != `{"id":"sess_new"}` {
		t.Errorf("body = %q", rec.Body.String())
	}
	call := <-calls
	if call.Path != "/v1/sessions" || call.Auth != "Bearer secret" {
		t.Errorf("create call = %+v", call)
	}
	if call.Body != `{"cwd":"/work","provider":"openai"}` {
		t.Errorf("create body = %q", call.Body)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/sessions", "", true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("空体 POST /api/sessions status = %d: %s", rec.Code, rec.Body.String())
	}
	call = <-calls
	if call.Body != "{}" {
		t.Errorf("空体 create = %q，想要 {}", call.Body)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/sessions", `{}`, false)
	if rec.Code != http.StatusForbidden {
		t.Errorf("无 X-Reassay status = %d，想要 403", rec.Code)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/sessions/sess_new/send", `{"text":"hi"}`, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("创建后 send status = %d: %s", rec.Code, rec.Body.String())
	}
	call = <-calls
	if call.Path != "/v1/sessions/sess_new/send" || call.Body != `{"text":"hi"}` {
		t.Errorf("send call = %+v", call)
	}
}

func TestProxySessionSend(t *testing.T) {
	mcp, calls := fakeMCP(t)
	server, _ := newTestServerConfig(t, Config{MCPURL: mcp.URL, MCPToken: "secret"})
	handler := server.Handler()

	rec := configurationRequest(t, handler, http.MethodPost, "/api/sessions/sess_1/send", `{"text":"hello"}`, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("send status = %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Body.String() != `{"status":"ok","usage":{"input":1,"output":2}}` {
		t.Errorf("send body = %q", rec.Body.String())
	}
	call := <-calls
	if call.Path != "/v1/sessions/sess_1/send" || call.Auth != "Bearer secret" {
		t.Errorf("send call = %+v", call)
	}
	if call.Body != `{"text":"hello"}` {
		t.Errorf("send 转发 body = %q", call.Body)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/sessions/sess_1/send", "", true)
	if rec.Code != http.StatusOK {
		t.Fatalf("空体 send status = %d: %s", rec.Code, rec.Body.String())
	}
	call = <-calls
	if call.Body != "{}" {
		t.Errorf("空体 send = %q，想要 {}", call.Body)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/sessions/sess_1/send", `{"killed":true}`, true)
	if rec.Code != http.StatusConflict {
		t.Errorf("409 透传 status = %d，想要 409: %s", rec.Code, rec.Body.String())
	}
	if rec.Body.String() != `{"error":"killed"}` {
		t.Errorf("409 body = %q", rec.Body.String())
	}
	if call = <-calls; call.Body != `{"killed":true}` {
		t.Errorf("409 转发 body = %q", call.Body)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/sessions/sess_1/send", `{`, true)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("坏 JSON status = %d，想要 400", rec.Code)
	}
	select {
	case extra := <-calls:
		t.Errorf("坏 JSON 不应请求 MCP: %+v", extra)
	default:
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/sessions/bad.id/send", `{}`, true)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("非法 session id status = %d，想要 400", rec.Code)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/sessions/sess_1/send", `{}`, false)
	if rec.Code != http.StatusForbidden {
		t.Errorf("无 X-Reassay status = %d，想要 403", rec.Code)
	}
}

func TestProxyMCPUnconfigured(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()

	for _, target := range []string{"/api/sessions", "/api/sessions/sess_1/send", "/api/sessions/sess_1/compact", "/api/sessions/sess_1/clear"} {
		rec := configurationRequest(t, handler, http.MethodPost, target, `{}`, true)
		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s status = %d，想要 503: %s", target, rec.Code, rec.Body.String())
			continue
		}
		if !strings.Contains(rec.Body.String(), "未配置 MCP 服务（-mcp）") {
			t.Errorf("%s body = %q，缺未配置提示", target, rec.Body.String())
		}
	}
}

func TestProxyMCPTokenFile(t *testing.T) {
	mcp, calls := fakeMCP(t)
	tokenPath := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(tokenPath, []byte("  file-secret\n"), 0o600); err != nil {
		t.Fatalf("写 token 文件: %v", err)
	}
	server, _ := newTestServerConfig(t, Config{MCPURL: mcp.URL + "/", MCPTokenFile: tokenPath})
	handler := server.Handler()

	rec := configurationRequest(t, handler, http.MethodPost, "/api/sessions/sess_1/compact", `{}`, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("token 文件 status = %d: %s", rec.Code, rec.Body.String())
	}
	call := <-calls
	if call.Path != "/v1/sessions/sess_1/compact" {
		t.Errorf("尾部斜杠处理 path = %q", call.Path)
	}
	if call.Auth != "Bearer file-secret" {
		t.Errorf("token 文件 Authorization = %q", call.Auth)
	}

	direct, directCalls := fakeMCP(t)
	serverDirect, _ := newTestServerConfig(t, Config{MCPURL: direct.URL, MCPToken: "direct", MCPTokenFile: tokenPath})
	rec = configurationRequest(t, serverDirect.Handler(), http.MethodPost, "/api/sessions", `{}`, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("直接 token status = %d: %s", rec.Code, rec.Body.String())
	}
	call = <-directCalls
	if call.Auth != "Bearer direct" {
		t.Errorf("直接 token 应优先 = %q", call.Auth)
	}
}

func TestProxyMCPTokenFileFailure(t *testing.T) {
	mcp, _ := fakeMCP(t)
	server, _ := newTestServerConfig(t, Config{
		MCPURL: mcp.URL, MCPTokenFile: filepath.Join(t.TempDir(), "missing"),
	})
	rec := configurationRequest(t, server.Handler(), http.MethodPost, "/api/sessions", `{}`, true)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("token 文件读取失败 status = %d，想要 500: %s", rec.Code, rec.Body.String())
	}
}

func TestProxyMCPNetworkFailure(t *testing.T) {
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	deadURL := dead.URL
	dead.Close()
	server, _ := newTestServerConfig(t, Config{MCPURL: deadURL, MCPToken: "secret"})
	rec := configurationRequest(t, server.Handler(), http.MethodPost, "/api/sessions", `{}`, true)
	if rec.Code != http.StatusBadGateway {
		t.Errorf("连不上 MCP status = %d，想要 502: %s", rec.Code, rec.Body.String())
	}
}
