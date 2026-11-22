package host

// 对账端点测的是「已经发生的改动」如何补进链，以及这条路径不重放、不吞改动：
// 首次只建基准、第二次只记一次、再点一次是幂等、删除/改名各自成对、撤销
// 真的能把世界还原。

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"reassay/world"
)

// post 发一个带写端点约定的空 POST：X-Reassay 是跨站防护要求的自定义头，
// /api/sync 不要 body。
func post(t *testing.T, handler http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, target, nil)
	req.Header.Set("X-Reassay", "1")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

// doSync 是一次成功的对账，顺便把响应解出来。
func doSync(t *testing.T, server *Server) syncResponse {
	t.Helper()
	rec := post(t, server.Handler(), "/api/sync")
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/sync 状态 = %d，想要 200：%s", rec.Code, rec.Body.String())
	}
	var got syncResponse
	decodeJSON(t, rec, &got)
	return got
}

// baselinePath 是测试里直接检查的文件位置；它由 world 决定，host 不另拼。
func baselinePath(server *Server) string {
	return filepath.Join(server.k.World().State(), "baseline.json")
}

// TestSyncCreatesBaseline 首次对账只建立基准：链长度不变、不假装记了改动。
func TestSyncCreatesBaseline(t *testing.T) {
	server, _ := newTestServer(t)

	status := get(t, server.Handler(), "/api/sync")
	var before syncStatusResponse
	decodeJSON(t, status, &before)
	if before.Baseline {
		t.Fatal("还没对过账，baseline 应为 false")
	}

	got := doSync(t, server)
	if !got.Baseline || !got.Created {
		t.Fatalf("首次对账 = %+v，想要 baseline/created 都为 true", got)
	}
	if got.Pairs != 0 || got.Seq != 0 {
		t.Fatalf("首次对账 pairs=%d seq=%d，想要 0/0", got.Pairs, got.Seq)
	}
	if _, err := os.Stat(baselinePath(server)); err != nil {
		t.Fatalf("基线文件应存在：%v", err)
	}
	head, err := server.k.Chain().Head()
	if err != nil {
		t.Fatal(err)
	}
	if head != 0 {
		t.Fatalf("首次对账不该写链，链头 = %d", head)
	}
}

// TestSyncRecordsSpliceWithoutReplaying 改动一个已有文件：链上是一条 splice，
// 但世界内容仍是调用之前的样子——对账只记录，不重放。
func TestSyncRecordsSpliceWithoutReplaying(t *testing.T) {
	server, root := newTestServer(t)
	path := filepath.Join(root, "a.txt")
	if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	doSync(t, server)

	if err := os.WriteFile(path, []byte("two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := doSync(t, server)
	if got.Created {
		t.Fatal("第二次对账不该再是 created")
	}
	if got.Pairs != 1 || got.Seq <= 0 {
		t.Fatalf("pairs=%d seq=%d，想要 1 与正数", got.Pairs, got.Seq)
	}
	if got.Changed != 1 || got.Added != 0 || got.Removed != 0 {
		t.Fatalf("changed/added/removed = %d/%d/%d，想要 1/0/0", got.Changed, got.Added, got.Removed)
	}

	tail, ok, err := server.k.Chain().Tail()
	if err != nil || !ok {
		t.Fatalf("链尾: ok=%v err=%v", ok, err)
	}
	if len(tail.Pairs) != 1 || tail.Pairs[0].Forward.Kind != world.KindSplice {
		t.Fatalf("链尾指令 = %+v，想要一条 fs.splice", tail.Pairs)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "two\n" {
		t.Fatalf("文件内容被对账改成了 %q；对账不该重放", content)
	}
}

// TestSyncIsIdempotent 没有新改动时只更新基准，不追加链记录。
func TestSyncIsIdempotent(t *testing.T) {
	server, root := newTestServer(t)
	path := filepath.Join(root, "a.txt")
	if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	doSync(t, server)
	if err := os.WriteFile(path, []byte("two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	first := doSync(t, server)

	second := doSync(t, server)
	if second.Pairs != 0 || second.Seq != 0 {
		t.Fatalf("再次对账 pairs=%d seq=%d，想要 0/0", second.Pairs, second.Seq)
	}
	if second.Changed != 0 || second.Added != 0 || second.Removed != 0 {
		t.Fatalf("再次对账 changed/added/removed = %d/%d/%d，想要 0/0/0",
			second.Changed, second.Added, second.Removed)
	}
	if second.Time < first.Time {
		t.Errorf("基准时间倒退了：%d → %d", first.Time, second.Time)
	}
	if _, pending, err := server.k.Chain().Interrupted(); err != nil || pending {
		t.Errorf("对账成功后不该留下 pending 记号：pending=%v err=%v", pending, err)
	}
}

// TestSyncRecordsRemovalAndUndo 删除一个文件：链尾是 fs.rm，撤销后文件回来。
func TestSyncRecordsRemovalAndUndo(t *testing.T) {
	server, root := newTestServer(t)
	path := filepath.Join(root, "gone.txt")
	if err := os.WriteFile(path, []byte("bytes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	doSync(t, server)

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	got := doSync(t, server)
	if got.Pairs != 1 {
		t.Fatalf("pairs = %d，想要 1", got.Pairs)
	}
	if got.Removed != 1 || got.Added != 0 || got.Changed != 0 {
		t.Fatalf("changed/added/removed = %d/%d/%d，想要 0/0/1", got.Changed, got.Added, got.Removed)
	}
	tail, ok, err := server.k.Chain().Tail()
	if err != nil || !ok {
		t.Fatalf("链尾: ok=%v err=%v", ok, err)
	}
	if len(tail.Pairs) != 1 || tail.Pairs[0].Forward.Kind != world.KindRm {
		t.Fatalf("链尾指令 = %+v，想要一条 fs.rm", tail.Pairs)
	}

	if _, err := server.k.Chain().Undo(server.k.World()); err != nil {
		t.Fatalf("撤销: %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("撤销后文件没回来：%v", err)
	}
	if string(content) != "bytes\n" {
		t.Fatalf("撤销后内容 = %q，想要 bytes\\n", content)
	}
}

// TestSyncRecordsRename 同字节改名：链尾是一条 fs.mv，而不是一删一增。
func TestSyncRecordsRename(t *testing.T) {
	server, root := newTestServer(t)
	oldPath := filepath.Join(root, "old.txt")
	newPath := filepath.Join(root, "new.txt")
	content := []byte("same bytes\n")
	if err := os.WriteFile(oldPath, content, 0o644); err != nil {
		t.Fatal(err)
	}
	doSync(t, server)

	if err := os.Rename(oldPath, newPath); err != nil {
		t.Fatal(err)
	}
	got := doSync(t, server)
	if got.Pairs != 1 {
		t.Fatalf("pairs = %d，想要 1", got.Pairs)
	}
	tail, ok, err := server.k.Chain().Tail()
	if err != nil || !ok {
		t.Fatalf("链尾: ok=%v err=%v", ok, err)
	}
	if len(tail.Pairs) != 1 {
		t.Fatalf("链尾指令数 = %d，想要 1", len(tail.Pairs))
	}
	forward := tail.Pairs[0].Forward
	if forward.Kind != world.KindMv || forward.Src != "old.txt" || forward.Dst != "new.txt" {
		t.Fatalf("链尾指令 = %+v，想要 fs.mv old.txt → new.txt", forward)
	}
}

// TestSyncStatusReportsBaseline 有基准之后 GET 给出时间。
func TestSyncStatusReportsBaseline(t *testing.T) {
	server, _ := newTestServer(t)
	created := doSync(t, server)

	rec := get(t, server.Handler(), "/api/sync")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/sync 状态 = %d", rec.Code)
	}
	var got syncStatusResponse
	decodeJSON(t, rec, &got)
	if !got.Baseline {
		t.Fatal("对过账之后 baseline 应为 true")
	}
	if got.Time != created.Time {
		t.Fatalf("time = %d，想要 %d", got.Time, created.Time)
	}
}

// TestSyncMethods 方法不对各自 405；GET /api/sync 仍然正常。
func TestSyncMethods(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()

	// 只读端点也必须继续给出 Allow。
	rec := post(t, handler, "/api/workspace")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /api/workspace 状态 = %d，想要 405", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
		t.Errorf("POST /api/workspace Allow = %q，想要 GET, HEAD", allow)
	}

	if rec := get(t, handler, "/api/sync"); rec.Code != http.StatusOK {
		t.Errorf("GET /api/sync 状态 = %d，想要 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/sync", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE /api/sync 状态 = %d，想要 405", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); allow != "GET, HEAD, POST" {
		t.Errorf("DELETE /api/sync Allow = %q，想要 GET, HEAD, POST", allow)
	}
}

// TestSyncRejectsCrossSitePost 写端点不能被任意网页用裸 POST 打到：
// 自定义头挡住跨站预检，Origin 同源检查挡住不带预检的旧式请求。
func TestSyncRejectsCrossSitePost(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()

	cases := []struct {
		name    string
		header  bool
		origin  string
		want    int
		wantErr string
	}{
		{name: "没有自定义头", origin: "", want: http.StatusForbidden, wantErr: "forbidden"},
		{name: "跨源 Origin", header: true, origin: "https://evil.example", want: http.StatusForbidden, wantErr: "forbidden"},
		{name: "同源 Origin", header: true, origin: "http://example.com", want: http.StatusOK},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodPost, "/api/sync", nil)
		if tc.header {
			req.Header.Set("X-Reassay", "1")
		}
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s 状态 = %d，想要 %d：%s", tc.name, rec.Code, tc.want, rec.Body.String())
			continue
		}
		if tc.wantErr != "" {
			var body map[string]string
			decodeJSON(t, rec, &body)
			if body["error"] != tc.wantErr {
				t.Errorf("%s error = %q，想要 %q", tc.name, body["error"], tc.wantErr)
			}
		}
	}
}
