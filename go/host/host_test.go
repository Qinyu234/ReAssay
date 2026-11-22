package host

// 这里测的是 HTTP 层的契约，不是 world/chain 自己的语义：状态码、JSON 形状、
// 路径参数原样交给 world、SSE 真能流出 chain/record。全部用 httptest，不占端口。

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"reassay/store"
	"reassay/world"
)

// newTestServer 起一个临时世界 + 临时会话库。会话库放在世界之外，
// 免得测试自己造出来的库文件混进 /api/files 的结果。
func newTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	root := t.TempDir()
	dbDir := t.TempDir()
	server, err := Open(Config{Root: root, DB: filepath.Join(dbDir, "test.db"), SetupDir: t.TempDir()})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		if err := server.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return server, root
}

// get 发一个 GET 并返回 recorder。不走网络，够测普通 JSON 端点。
func get(t *testing.T, handler http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func decodeJSON(t *testing.T, rec *httptest.ResponseRecorder, into any) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), into); err != nil {
		t.Fatalf("响应不是合法 JSON: %v\n%s", err, rec.Body.String())
	}
}

// TestSessionDetail 覆盖 /api/sessions/{id}：事件原样给出、不存在 404。
func TestSessionDetail(t *testing.T) {
	server, root := newTestServer(t)
	session, err := server.store.Resume(root, "prov", "model-a")
	if err != nil {
		t.Fatalf("建会话: %v", err)
	}
	if err := server.store.Append(session,
		store.Event{Type: "message", Role: "user", Content: "看一下目录", Time: 1000},
		store.Event{
			Type: "message", Role: "tool", ToolCallID: "call_1",
			Content: "a.txt", Time: 2000, FsSeq: 7,
		},
	); err != nil {
		t.Fatalf("写会话: %v", err)
	}

	rec := get(t, server.Handler(), "/api/sessions/"+session.ID())
	if rec.Code != http.StatusOK {
		t.Fatalf("状态 = %d，想要 200", rec.Code)
	}
	var detail sessionDetail
	decodeJSON(t, rec, &detail)
	if detail.ID != session.ID() || detail.Title != "看一下目录" {
		t.Errorf("detail = %+v", detail)
	}
	if len(detail.Events) != 2 {
		t.Fatalf("事件数 = %d，想要 2", len(detail.Events))
	}
	// 工具事件必须原样带出 tool_call_id 与 fs_seq：界面靠它们去链里找记录。
	if got := detail.Events[1]; got.ToolCallID != "call_1" || got.FsSeq != 7 {
		t.Errorf("工具事件 = %+v", got)
	}

	rec = get(t, server.Handler(), "/api/sessions/nope")
	if rec.Code != http.StatusNotFound {
		t.Errorf("不存在的会话状态 = %d，想要 404", rec.Code)
	}
}

// TestWorkspace 覆盖 /api/workspace 的空链、追加后链头、崩溃记号。
func TestWorkspace(t *testing.T) {
	server, _ := newTestServer(t)

	rec := get(t, server.Handler(), "/api/workspace")
	if rec.Code != http.StatusOK {
		t.Fatalf("状态 = %d，想要 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	var empty workspaceResponse
	decodeJSON(t, rec, &empty)
	if empty.Root != server.k.World().Root() {
		t.Errorf("root = %q，想要 %q", empty.Root, server.k.World().Root())
	}
	if empty.Chain.Head != 0 || empty.Chain.Hash != "" || empty.Chain.Pending {
		t.Errorf("空链的 chain = %+v", empty.Chain)
	}
	if empty.Running {
		t.Error("running 在切片 1 必须恒为 false")
	}
	if empty.Time == 0 {
		t.Error("time 不能是 0")
	}

	record, err := server.k.Chain().Append("echo hi", nil)
	if err != nil {
		t.Fatalf("追加链记录: %v", err)
	}
	if err := server.k.Chain().Begin("正在写"); err != nil {
		t.Fatalf("留崩溃记号: %v", err)
	}
	rec = get(t, server.Handler(), "/api/workspace")
	var live workspaceResponse
	decodeJSON(t, rec, &live)
	if live.Chain.Head != record.Seq || live.Chain.Hash != record.Hash {
		t.Errorf("chain = %+v，想要 head=%d hash=%s", live.Chain, record.Seq, record.Hash)
	}
	if !live.Chain.Pending {
		t.Error("pending 应为 true")
	}
	if err := server.k.Chain().End(); err != nil {
		t.Fatalf("清崩溃记号: %v", err)
	}
}

// TestSessions 覆盖 /api/sessions 的形状与按 time 降序。
func TestSessions(t *testing.T) {
	server, root := newTestServer(t)

	first, err := server.store.Resume(root, "prov", "model-a")
	if err != nil {
		t.Fatalf("建会话 a: %v", err)
	}
	if err := server.store.Append(first, store.Event{
		Type: "message", Role: "user", Content: "第一件事", Time: 1000,
	}); err != nil {
		t.Fatalf("写会话 a: %v", err)
	}
	second, err := server.store.Resume(root, "prov", "model-b")
	if err != nil {
		t.Fatalf("建会话 b: %v", err)
	}
	if err := server.store.Append(second, store.Event{
		Type: "message", Role: "user", Content: "第二件事\n第二行", Time: 2000,
	}); err != nil {
		t.Fatalf("写会话 b: %v", err)
	}

	rec := get(t, server.Handler(), "/api/sessions")
	if rec.Code != http.StatusOK {
		t.Fatalf("状态 = %d，想要 200", rec.Code)
	}
	var got []sessionSummary
	decodeJSON(t, rec, &got)
	if len(got) != 2 {
		t.Fatalf("会话数 = %d，想要 2", len(got))
	}
	if got[0].ID != second.ID() || got[1].ID != first.ID() {
		t.Errorf("顺序 = %s,%s，想要按 time 降序 %s,%s",
			got[0].ID, got[1].ID, second.ID(), first.ID())
	}
	if got[0].Time != 2000 || got[0].Events != 1 {
		t.Errorf("最近会话 = %+v", got[0])
	}
	if want := "第二件事 第二行"; got[0].Title != want {
		t.Errorf("标题 = %q，想要 %q", got[0].Title, want)
	}
}

// TestChainEndpoints 覆盖分页、before 排他上界、单条记录与不存在的 seq。
func TestChainEndpoints(t *testing.T) {
	server, _ := newTestServer(t)
	for i := 1; i <= 3; i++ {
		if _, err := server.k.Chain().Append(fmt.Sprintf("cmd %d", i), nil); err != nil {
			t.Fatalf("追加第 %d 条: %v", i, err)
		}
	}

	rec := get(t, server.Handler(), "/api/chain")
	var page chainResponse
	decodeJSON(t, rec, &page)
	if page.Head != 3 || len(page.Records) != 3 {
		t.Fatalf("head=%d records=%d，想要 3/3", page.Head, len(page.Records))
	}
	for i, want := range []int64{3, 2, 1} {
		if page.Records[i].Seq != want {
			t.Errorf("records[%d].Seq = %d，想要 %d", i, page.Records[i].Seq, want)
		}
	}

	// limit 是截尾：先给最近的。
	rec = get(t, server.Handler(), "/api/chain?limit=2")
	var limited chainResponse
	decodeJSON(t, rec, &limited)
	if len(limited.Records) != 2 || limited.Records[0].Seq != 3 || limited.Records[1].Seq != 2 {
		t.Errorf("limit=2 = %+v", limited.Records)
	}

	// before 是排他的：before=2 只给 seq 1。
	rec = get(t, server.Handler(), "/api/chain?before=2")
	var older chainResponse
	decodeJSON(t, rec, &older)
	if len(older.Records) != 1 || older.Records[0].Seq != 1 {
		t.Errorf("before=2 = %+v", older.Records)
	}

	rec = get(t, server.Handler(), "/api/chain/2")
	if rec.Code != http.StatusOK {
		t.Fatalf("单条状态 = %d", rec.Code)
	}
	var record world.Record
	decodeJSON(t, rec, &record)
	if record.Seq != 2 {
		t.Errorf("单条 seq = %d，想要 2", record.Seq)
	}

	rec = get(t, server.Handler(), "/api/chain/99")
	if rec.Code != http.StatusNotFound {
		t.Errorf("不存在的 seq 状态 = %d，想要 404", rec.Code)
	}

	rec = get(t, server.Handler(), "/api/chain/abc")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("非法 seq 状态 = %d，想要 400", rec.Code)
	}
}

// TestChainLimitClamped 覆盖 limit=9999 被夹到 500。
// 直接塞 505 条：链的追加本来就要重读整条链，这里顺带证明分页是按尾取。
func TestChainLimitClamped(t *testing.T) {
	server, _ := newTestServer(t)
	const total = 505
	for i := 1; i <= total; i++ {
		if _, err := server.k.Chain().Append(fmt.Sprintf("cmd %d", i), nil); err != nil {
			t.Fatalf("追加第 %d 条: %v", i, err)
		}
	}

	rec := get(t, server.Handler(), "/api/chain?limit=9999")
	var page chainResponse
	decodeJSON(t, rec, &page)
	if len(page.Records) != chainMaxLimit {
		t.Fatalf("条数 = %d，想要夹到 %d", len(page.Records), chainMaxLimit)
	}
	if page.Head != total || page.Records[0].Seq != total {
		t.Errorf("head=%d 首条=%d，想要 %d", page.Head, page.Records[0].Seq, total)
	}
	if last := page.Records[len(page.Records)-1].Seq; last != total-int64(chainMaxLimit)+1 {
		t.Errorf("末条 seq = %d", last)
	}
	if clampLimit(9999) != chainMaxLimit {
		t.Errorf("clampLimit(9999) = %d", clampLimit(9999))
	}
}

// TestFiles 覆盖 /api/files 的排序、目录标记、点文件不可见与缺省路径。
func TestFiles(t *testing.T) {
	server, root := newTestServer(t)
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "dir", "b.txt"), []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	// 点开头的不属于世界。
	if err := os.WriteFile(filepath.Join(root, ".hidden"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	rec := get(t, server.Handler(), "/api/files")
	if rec.Code != http.StatusOK {
		t.Fatalf("状态 = %d", rec.Code)
	}
	var listing filesResponse
	decodeJSON(t, rec, &listing)
	if listing.Path != "" || len(listing.Entries) != 2 {
		t.Fatalf("根目录 = %+v", listing)
	}
	if listing.Entries[0].Name != "a.txt" || listing.Entries[0].Dir {
		t.Errorf("entries[0] = %+v", listing.Entries[0])
	}
	if listing.Entries[1].Name != "dir" || !listing.Entries[1].Dir {
		t.Errorf("entries[1] = %+v", listing.Entries[1])
	}

	rec = get(t, server.Handler(), "/api/files?path=dir")
	var sub filesResponse
	decodeJSON(t, rec, &sub)
	if len(sub.Entries) != 1 || sub.Entries[0].Name != "b.txt" || sub.Entries[0].Dir {
		t.Errorf("dir 目录 = %+v", sub.Entries)
	}
}

// TestFile 覆盖 /api/file 的正常读取、404、以及读目录被拒。
func TestFile(t *testing.T) {
	server, root := newTestServer(t)
	const text = "hello 世界\n"
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "dir"), 0o755); err != nil {
		t.Fatal(err)
	}

	rec := get(t, server.Handler(), "/api/file?path=a.txt")
	if rec.Code != http.StatusOK {
		t.Fatalf("状态 = %d", rec.Code)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q", got)
	}
	var file fileResponse
	decodeJSON(t, rec, &file)
	if file.Path != "a.txt" || file.Content != text || file.Bytes != len(text) || file.Truncated {
		t.Errorf("文件响应 = %+v", file)
	}

	rec = get(t, server.Handler(), "/api/file?path=missing.txt")
	if rec.Code != http.StatusNotFound {
		t.Errorf("不存在文件状态 = %d，想要 404", rec.Code)
	}

	rec = get(t, server.Handler(), "/api/file?path=dir")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("读目录状态 = %d，想要 400", rec.Code)
	}
}

// TestFileTruncated 覆盖超过 512 KiB 的截断。
func TestFileTruncated(t *testing.T) {
	server, root := newTestServer(t)
	body := strings.Repeat("a", maxFileBytes+7)
	if err := os.WriteFile(filepath.Join(root, "big.txt"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	rec := get(t, server.Handler(), "/api/file?path=big.txt")
	if rec.Code != http.StatusOK {
		t.Fatalf("状态 = %d", rec.Code)
	}
	var file fileResponse
	decodeJSON(t, rec, &file)
	if !file.Truncated {
		t.Error("truncated 应为 true")
	}
	if file.Bytes != maxFileBytes || len(file.Content) != maxFileBytes {
		t.Errorf("bytes=%d len(content)=%d，想要 %d", file.Bytes, len(file.Content), maxFileBytes)
	}
}

// TestTraversalRejected 覆盖路径穿越：world 拒绝，HTTP 层只回 400，
// 且响应里不能出现宿主路径（根目录或穿越目标目录都不行）。
func TestTraversalRejected(t *testing.T) {
	server, root := newTestServer(t)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("top secret"), 0o644); err != nil {
		t.Fatal(err)
	}

	targets := []string{
		"/api/file?path=../../secret.txt",
		"/api/file?path=..%2F..%2Fsecret.txt",
		"/api/file?path=/etc/passwd",
		"/api/files?path=../..",
		"/api/files?path=dir/../..",
	}
	for _, target := range targets {
		rec := get(t, server.Handler(), target)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s 状态 = %d，想要 400", target, rec.Code)
			continue
		}
		body := rec.Body.String()
		for _, leak := range []string{root, filepath.ToSlash(root), outside, filepath.ToSlash(outside)} {
			if leak != "" && strings.Contains(body, leak) {
				t.Errorf("%s 的响应泄露了宿主路径 %q: %s", target, leak, body)
			}
		}
		if strings.Contains(body, "top secret") {
			t.Errorf("%s 读到了世界外的内容", target)
		}
	}
}

// TestMethodNotAllowed 覆盖方法不对一律 405。
func TestMethodNotAllowed(t *testing.T) {
	server, _ := newTestServer(t)
	cases := []struct{ method, target string }{
		{http.MethodPost, "/api/workspace"},
		{http.MethodPut, "/api/file"},
		{http.MethodDelete, "/api/chain/1"},
		{http.MethodPut, "/api/events"},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		server.Handler().ServeHTTP(rec, httptest.NewRequest(tc.method, tc.target, nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s %s 状态 = %d，想要 405", tc.method, tc.target, rec.Code)
		}
	}
}

// TestOpenRejectsTamperedChain 覆盖 Open 的链校验：链被改过就拒绝启动。
func TestOpenRejectsTamperedChain(t *testing.T) {
	root := t.TempDir()
	w, err := world.Open(root)
	if err != nil {
		t.Fatalf("打开世界: %v", err)
	}
	chain, err := world.OpenChain(w.State())
	if err != nil {
		t.Fatalf("打开链: %v", err)
	}
	if _, err := chain.Append("echo hi", nil); err != nil {
		t.Fatalf("追加: %v", err)
	}
	raw, err := os.ReadFile(chain.Path())
	if err != nil {
		t.Fatal(err)
	}
	tampered := bytes.Replace(raw, []byte(`"cmd":"echo hi"`), []byte(`"cmd":"echo pwn"`), 1)
	if bytes.Equal(raw, tampered) {
		t.Fatal("测试没改到链内容")
	}
	if err := os.WriteFile(chain.Path(), tampered, 0o644); err != nil {
		t.Fatal(err)
	}

	dbDir := t.TempDir()
	if _, err := Open(Config{Root: root, DB: filepath.Join(dbDir, "test.db")}); err == nil {
		t.Fatal("链校验失败时 Open 必须拒绝启动")
	}
}

// TestSSE 用带超时的 context 读至少两条 chain/record：
// 先连上 SSE，再写两条链记录，事件应由轮询 tailer 推过来。
func TestSSE(t *testing.T) {
	server, _ := newTestServer(t)
	httpServer := httptest.NewServer(server.Handler())
	defer httpServer.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		httpServer.URL+"/api/events?after=0", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := httpServer.Client().Do(req)
	if err != nil {
		t.Fatalf("连 SSE: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("SSE 状态 = %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("SSE Content-Type = %q", ct)
	}

	for i := 1; i <= 2; i++ {
		if _, err := server.k.Chain().Append(fmt.Sprintf("echo %d", i), nil); err != nil {
			t.Fatalf("追加第 %d 条: %v", i, err)
		}
	}

	type envelope struct {
		Seq    int64        `json:"seq"`
		Type   string       `json:"type"`
		Time   int64        `json:"time"`
		Data   world.Record `json:"data"`
		Source string       `json:"source"`
	}
	var got []envelope
	reader := bufio.NewReader(resp.Body)
	deadline := time.Now().Add(8 * time.Second)
	for len(got) < 2 {
		if time.Now().After(deadline) {
			t.Fatalf("只收到 %d 条 chain/record", len(got))
		}
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("读 SSE（已收 %d 条）: %v", len(got), err)
		}
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var ev envelope
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &ev); err != nil {
			t.Fatalf("事件不是合法 JSON: %v", err)
		}
		if ev.Type == "chain/record" {
			got = append(got, ev)
		}
	}

	if got[0].Source != "actual" || got[1].Source != "actual" {
		t.Errorf("source = %q,%q，想要 actual", got[0].Source, got[1].Source)
	}
	if got[0].Data.Seq != 1 || got[1].Data.Seq != 2 {
		t.Errorf("记录 seq = %d,%d，想要 1,2", got[0].Data.Seq, got[1].Data.Seq)
	}
	if got[0].Seq >= got[1].Seq {
		t.Errorf("事件 seq 没有递增：%d,%d", got[0].Seq, got[1].Seq)
	}
	if got[0].Time == 0 || got[1].Time == 0 {
		t.Error("事件 time 不能是 0")
	}
}

// TestHubWindowAndGap 覆盖事件窗口：只留最近 512 条，after 太旧先算缺口。
func TestHubWindowAndGap(t *testing.T) {
	h := newHub()
	for i := 0; i < eventWindow+1; i++ {
		h.publish(world.Record{Seq: int64(i + 1), At: time.UnixMilli(1000)})
	}

	sub := h.subscribe(0)
	defer h.unsubscribe(sub.ch)
	if sub.gap != 1 {
		t.Errorf("gap = %d，想要 1（第 1 条已被窗口挤掉）", sub.gap)
	}
	if len(sub.backlog) != eventWindow {
		t.Fatalf("backlog = %d，想要 %d", len(sub.backlog), eventWindow)
	}
	if sub.backlog[0].Seq != 2 {
		t.Errorf("backlog 首条事件 seq = %d，想要 2", sub.backlog[0].Seq)
	}

	// after 正好落在窗口最老的那条上：没有缺口，只补它之后的。
	fresh := h.subscribe(2)
	defer h.unsubscribe(fresh.ch)
	if fresh.gap != 0 {
		t.Errorf("after=2 的 gap = %d，想要 0", fresh.gap)
	}
	if len(fresh.backlog) != eventWindow-1 {
		t.Errorf("after=2 的 backlog = %d，想要 %d", len(fresh.backlog), eventWindow-1)
	}
}

// TestHubSlowSubscriberDropped 覆盖慢客户端：channel 满就断开，不阻塞发布者。
func TestHubSlowSubscriberDropped(t *testing.T) {
	h := newHub()
	sub := h.subscribe(0)
	for i := 0; i < subscriberBuffer+1; i++ {
		h.publish(world.Record{Seq: int64(i + 1), At: time.UnixMilli(1000)})
	}

	count := 0
	for range sub.ch {
		count++
	}
	if count != subscriberBuffer {
		t.Errorf("断开前收到 %d 条，想要 %d", count, subscriberBuffer)
	}
	// 已被摘掉的订阅者不应再让 publish panic。
	h.publish(world.Record{Seq: 999, At: time.UnixMilli(1000)})
	h.close()
}

// TestEmbeddedIndexAndAPIFallback 覆盖默认静态接线：/ 由 go/web 的内嵌
// 界面服务，未知的 /api/* 仍然是 JSON 404，不会落进静态目录。
func TestEmbeddedIndexAndAPIFallback(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()

	rec := get(t, handler, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / 状态 = %d，想要 200", rec.Code)
	}
	if contentType := rec.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "text/html") {
		t.Fatalf("GET / Content-Type = %q，想要 text/html", contentType)
	}
	if body := rec.Body.String(); !strings.Contains(body, "<title>") {
		t.Fatalf("GET / 响应里没有 <title>：%q", body)
	}

	rec = get(t, handler, "/api/nope")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /api/nope 状态 = %d，想要 404", rec.Code)
	}
	if contentType := rec.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
		t.Fatalf("GET /api/nope Content-Type = %q，想要 application/json", contentType)
	}
	var body map[string]string
	decodeJSON(t, rec, &body)
	if body["error"] != "not found" {
		t.Fatalf("GET /api/nope body = %v，想要 not found", body)
	}
}
