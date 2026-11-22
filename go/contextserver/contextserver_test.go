package contextserver_test

// contextserver 的测试：真实世界 + 真实链 + 真实 SQLite 会话库，没有假货。
// 这里要验的是「读到的是哪一版」「世界变了知不知道」「预算裁掉了什么」，
// 全都是本地状态，没有理由用假货。

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reassay/contextserver"
	"reassay/store"
	"reassay/world"
)

type fixture struct {
	root    string
	db      string
	server  *contextserver.Server
	front   *httptest.Server
	store   *store.Store
	session *store.Session
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	return newFixtureWith(t, nil)
}

// newFixtureWith 让 exec 的测试在起服务前改 Config：世界还是真世界，
// 只是把 modelserver 地址指到本地假货。
func newFixtureWith(t *testing.T, configure func(*contextserver.Config)) *fixture {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatalf("造文件：%v", err)
	}
	db := filepath.Join(t.TempDir(), "sessions.db")

	cfg := contextserver.Config{Root: root, DB: db}
	if configure != nil {
		configure(&cfg)
	}
	server, err := contextserver.New(cfg)
	if err != nil {
		t.Fatalf("起 contextserver：%v", err)
	}
	t.Cleanup(func() { server.Close() })

	// 第二个句柄连同一个库：测试要直接看事件有没有落下去。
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
	return &fixture{root: root, db: db, server: server, front: front, store: own, session: session}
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

// recordRead 走一次 POST /v1/read。
func (f *fixture) recordRead(t *testing.T, path string) map[string]any {
	t.Helper()
	payload := fmt.Sprintf(`{"session":%q,"path":%q,"via":"read"}`, f.session.ID(), path)
	response, raw := f.do(t, http.MethodPost, "/v1/read", f.server.Token(), strings.NewReader(payload))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("记读失败：%d %s", response.StatusCode, raw)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("回应读不出来：%v", err)
	}
	return got
}

func (f *fixture) context(t *testing.T, query string) contextserver.Context {
	t.Helper()
	path := "/v1/context?session=" + f.session.ID() + query
	response, raw := f.do(t, http.MethodGet, path, f.server.Token(), nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("推导失败：%d %s", response.StatusCode, raw)
	}
	var got contextserver.Context
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("上下文读不出来：%v", err)
	}
	return got
}

func TestReadRecordsTheVersionSeen(t *testing.T) {
	f := newFixture(t)

	content, err := os.ReadFile(filepath.Join(f.root, "a.txt"))
	if err != nil {
		t.Fatalf("读文件：%v", err)
	}
	want := world.DigestOf(content)

	got := f.recordRead(t, "a.txt")
	if got["digest"] != want {
		t.Fatalf("记下的摘要 = %v，期望 %s", got["digest"], want)
	}
	if got["first_time"] != true {
		t.Fatalf("第一次读该是 first_time=true：%v", got)
	}
	// 同一版再读一次：仍然记一条事件，但不算新内容。
	if got := f.recordRead(t, "a.txt"); got["first_time"] != false {
		t.Fatalf("同一版再读该是 first_time=false：%v", got)
	}

	reloaded, err := f.store.Load(f.session.ID())
	if err != nil {
		t.Fatalf("重载会话：%v", err)
	}
	reads := reloaded.Reads()
	if len(reads) != 2 {
		t.Fatalf("读取账有 %d 条，期望 2 条（读是事件，不是状态）", len(reads))
	}
	if reads[0].Path != "a.txt" || reads[0].Digest != want {
		t.Fatalf("读取账 = %+v", reads[0])
	}
}

func TestContextMarksStaleAfterWorldChanges(t *testing.T) {
	f := newFixture(t)
	f.recordRead(t, "a.txt")

	context := f.context(t, "")
	if strings.Contains(context.Text, "[已变]") {
		t.Fatalf("世界还没变就标了已变：\n%s", context.Text)
	}
	if !strings.Contains(context.Text, "把 a.txt 改对") {
		t.Fatalf("上下文里没有目标：\n%s", context.Text)
	}
	if len(context.Reads) != 1 || context.Reads[0].Stale {
		t.Fatalf("读条目 = %+v", context.Reads)
	}

	// 直接改盘，模拟「另一条路径改了它」。
	if err := os.WriteFile(filepath.Join(f.root, "a.txt"), []byte("two\n"), 0o644); err != nil {
		t.Fatalf("改文件：%v", err)
	}
	context = f.context(t, "")
	if len(context.Reads) != 1 || !context.Reads[0].Stale {
		t.Fatalf("世界变了，读条目没标已变：%+v", context.Reads)
	}
	if !strings.Contains(context.Text, "[已变]") {
		t.Fatalf("文字里没有 [已变]：\n%s", context.Text)
	}

	// 重读之后就不再是旧的。
	f.recordRead(t, "a.txt")
	if context = f.context(t, ""); context.Reads[0].Stale {
		t.Fatalf("重读之后还标已变：%+v", context.Reads)
	}
}

func TestContextBudgetDropsReads(t *testing.T) {
	f := newFixture(t)
	for index := 0; index < 25; index++ {
		path := fmt.Sprintf("file-%02d.txt", index)
		if err := os.WriteFile(filepath.Join(f.root, path), []byte(strings.Repeat("x", 200)), 0o644); err != nil {
			t.Fatalf("造文件：%v", err)
		}
		f.recordRead(t, path)
	}
	context := f.context(t, "&budget=900")
	if len(context.Text) > 900+100 {
		t.Fatalf("上下文 %d 字节，超过预算 900 太多", len(context.Text))
	}
	if context.DroppedReads == 0 && !context.Truncated {
		t.Fatalf("预算裁掉了东西却没报：dropped=%d truncated=%v", context.DroppedReads, context.Truncated)
	}
	if context.Budget != 900 {
		t.Fatalf("Budget = %d", context.Budget)
	}
}

func TestReadNeedsAuthAndExistingSession(t *testing.T) {
	f := newFixture(t)

	payload := fmt.Sprintf(`{"session":%q,"path":"a.txt"}`, f.session.ID())
	if response, _ := f.do(t, http.MethodPost, "/v1/read", "", strings.NewReader(payload)); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("不带令牌：状态码 %d，期望 401", response.StatusCode)
	}
	if response, _ := f.do(t, http.MethodGet, "/v1/reads?session="+f.session.ID(), "", nil); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("不带令牌读账：状态码 %d，期望 401", response.StatusCode)
	}

	// 探活不要令牌：界面拿它判服务在不在。
	if response, _ := f.do(t, http.MethodGet, "/v1/health", "", nil); response.StatusCode != http.StatusOK {
		t.Fatalf("探活：状态码 %d", response.StatusCode)
	}

	missing := fmt.Sprintf(`{"session":%q,"path":"a.txt"}`, "no-such-session")
	if response, _ := f.do(t, http.MethodPost, "/v1/read", f.server.Token(), strings.NewReader(missing)); response.StatusCode != http.StatusNotFound {
		t.Fatalf("不存在的会话：状态码 %d，期望 404", response.StatusCode)
	}

	missingFile := fmt.Sprintf(`{"session":%q,"path":"nope.txt"}`, f.session.ID())
	if response, _ := f.do(t, http.MethodPost, "/v1/read", f.server.Token(), strings.NewReader(missingFile)); response.StatusCode != http.StatusNotFound {
		t.Fatalf("不存在的文件：状态码 %d，期望 404", response.StatusCode)
	}
}

// TestChainAppearsInContext 证「改过什么」来自链，而不是来自谁的记忆。
func TestChainAppearsInContext(t *testing.T) {
	f := newFixture(t)
	chain, err := world.OpenChain(filepath.Join(f.root, world.StateDir))
	if err != nil {
		t.Fatalf("开链：%v", err)
	}
	pair := world.Pair{
		Forward: world.Op{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("two\n")},
		Inverse: world.Op{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("one\n")},
	}
	if _, err := chain.Append("echo two > a.txt", []world.Pair{pair}); err != nil {
		t.Fatalf("写链：%v", err)
	}

	context := f.context(t, "")
	if len(context.Changed) != 1 || context.Changed[0].Path != "a.txt" {
		t.Fatalf("改过 = %+v", context.Changed)
	}
	if context.Chain.Head != context.Changed[0].Seq {
		t.Fatalf("链头 %d 与改动序号 %d 不一致", context.Chain.Head, context.Changed[0].Seq)
	}
	if !strings.Contains(context.Text, "链 #1") {
		t.Fatalf("文字里没有链号：\n%s", context.Text)
	}
}
