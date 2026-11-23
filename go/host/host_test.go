package host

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

func newTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	return newTestServerConfig(t, Config{})
}

func newTestServerConfig(t *testing.T, cfg Config) (*Server, string) {
	t.Helper()
	root := cfg.Root
	if root == "" {
		root = t.TempDir()
		cfg.Root = root
	}
	if cfg.DB == "" {
		cfg.DB = filepath.Join(t.TempDir(), "test.db")
	}
	if cfg.SetupDir == "" {
		cfg.SetupDir = t.TempDir()
	}
	server, err := Open(cfg)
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
	if detail.Parent != "" || detail.Root != session.ID() || detail.Depth != 0 || detail.Kind != "root" {
		t.Errorf("lineage = parent %q root %q depth %d kind %q", detail.Parent, detail.Root, detail.Depth, detail.Kind)
	}
	if detail.Provider != "prov" || detail.Model != "model-a" {
		t.Errorf("provider/model = %q/%q", detail.Provider, detail.Model)
	}
	if len(detail.Events) != 2 {
		t.Fatalf("事件数 = %d，想要 2", len(detail.Events))
	}
	if got := detail.Events[1]; got.ToolCallID != "call_1" || got.FsSeq != 7 {
		t.Errorf("工具事件 = %+v", got)
	}

	rec = get(t, server.Handler(), "/api/sessions/nope")
	if rec.Code != http.StatusNotFound {
		t.Errorf("不存在的会话状态 = %d，想要 404", rec.Code)
	}
}

func TestSessionDetailLineage(t *testing.T) {
	server, root := newTestServer(t)
	parent, err := server.store.Create(root, "prov", "model-a")
	if err != nil {
		t.Fatalf("建父会话: %v", err)
	}
	child, err := server.store.CreateChild(root, "prov", "model-b", parent.ID(), 1)
	if err != nil {
		t.Fatalf("建子会话: %v", err)
	}

	rec := get(t, server.Handler(), "/api/sessions/"+child.ID())
	if rec.Code != http.StatusOK {
		t.Fatalf("状态 = %d，想要 200", rec.Code)
	}
	var detail sessionDetail
	decodeJSON(t, rec, &detail)
	if detail.Parent != parent.ID() || detail.Root != parent.ID() || detail.Depth != 1 || detail.Kind != "subagent" {
		t.Errorf("lineage = parent %q root %q depth %d kind %q", detail.Parent, detail.Root, detail.Depth, detail.Kind)
	}
	if detail.Provider != "prov" || detail.Model != "model-b" {
		t.Errorf("provider/model = %q/%q", detail.Provider, detail.Model)
	}
}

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

	rec = get(t, server.Handler(), "/api/chain?limit=2")
	var limited chainResponse
	decodeJSON(t, rec, &limited)
	if len(limited.Records) != 2 || limited.Records[0].Seq != 3 || limited.Records[1].Seq != 2 {
		t.Errorf("limit=2 = %+v", limited.Records)
	}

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

	fresh := h.subscribe(2)
	defer h.unsubscribe(fresh.ch)
	if fresh.gap != 0 {
		t.Errorf("after=2 的 gap = %d，想要 0", fresh.gap)
	}
	if len(fresh.backlog) != eventWindow-1 {
		t.Errorf("after=2 的 backlog = %d，想要 %d", len(fresh.backlog), eventWindow-1)
	}
}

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
	h.publish(world.Record{Seq: 999, At: time.UnixMilli(1000)})
	h.close()
}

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
