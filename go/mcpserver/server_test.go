package mcpserver_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"reassay/executor"
	"reassay/mcpserver"
	"reassay/store"
	"reassay/world"
)

type fixture struct {
	root     string
	db       string
	server   *mcpserver.Server
	front    *httptest.Server
	store    *store.Store
	session  *store.Session
	executor *executor.Executor
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	return newFixtureWith(t, nil, nil)
}

func newFixtureWith(t *testing.T, configure func(*mcpserver.Config), configureExecutor func(*executor.Config)) *fixture {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatalf("造文件：%v", err)
	}
	db := filepath.Join(t.TempDir(), "sessions.db")

	executorConfig := executor.Config{Root: root}
	if configureExecutor != nil {
		configureExecutor(&executorConfig)
	}
	worldExecutor, err := executor.Open(executorConfig)
	if err != nil {
		t.Fatalf("起 executor：%v", err)
	}

	cfg := mcpserver.Config{Root: root, DB: db, Executor: worldExecutor}
	if configure != nil {
		configure(&cfg)
	}
	server, err := mcpserver.New(cfg)
	if err != nil {
		t.Fatalf("起 mcpserver：%v", err)
	}
	t.Cleanup(func() { server.Close() })

	own, err := store.Open(db)
	if err != nil {
		t.Fatalf("开测试库：%v", err)
	}
	t.Cleanup(func() { own.Close() })
	session, err := own.Resume(root, "test", "m")
	if err != nil {
		t.Fatalf("建会话：%v", err)
	}
	if err := session.Append(store.Event{Role: "user", Content: "把 a.txt 改对"}); err != nil {
		t.Fatalf("写用户消息：%v", err)
	}

	front := httptest.NewServer(server.Handler())
	t.Cleanup(front.Close)
	return &fixture{root: root, db: db, server: server, front: front, store: own, session: session, executor: worldExecutor}
}

func (f *fixture) do(t *testing.T, method, path, token string, body io.Reader) (*http.Response, []byte) {
	t.Helper()
	request, err := http.NewRequest(method, f.front.URL+path, body)
	if err != nil {
		t.Fatalf("拼请求：%v", err)
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := f.front.Client().Do(request)
	if err != nil {
		t.Fatalf("发请求：%v", err)
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(response.Body)
	return response, raw
}

func (f *fixture) derive(t *testing.T, budget int) *mcpserver.Context {
	t.Helper()
	session, err := f.store.Load(f.session.ID())
	if err != nil {
		t.Fatalf("重载会话：%v", err)
	}
	context, err := f.server.Derive(session, budget)
	if err != nil {
		t.Fatalf("推导上下文：%v", err)
	}
	return context
}

func (f *fixture) files(t *testing.T) *store.Session {
	t.Helper()
	session, err := f.store.Load(f.session.ID())
	if err != nil {
		t.Fatalf("重载会话：%v", err)
	}
	return session
}

func (f *fixture) records(t *testing.T) []world.Record {
	t.Helper()
	chain, err := world.OpenChain(filepath.Join(f.root, world.StateDir))
	if err != nil {
		t.Fatalf("开链：%v", err)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatalf("读链：%v", err)
	}
	return records
}

func decodeJSON(t *testing.T, raw []byte, out any) {
	t.Helper()
	if err := json.Unmarshal(raw, out); err != nil {
		t.Fatalf("回应读不出来：%v（%s）", err, raw)
	}
}
