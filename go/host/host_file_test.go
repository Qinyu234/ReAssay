package host

// 受控保存端点的契约：base64 字节进、带 actor 的记录出；base 过期回 409 且
// 链不增；内容没变不落链；跨站防护与 GET 读取都还在。全部走 httptest。

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"reassay/kernel"
	"reassay/world"
)

// saveFile 按 POST /api/file 的约定发一次保存：text 转 base64，带自定义头。
func saveFile(t *testing.T, handler http.Handler, path, text, base string) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(fileSaveRequest{
		Path: path,
		Text: base64.StdEncoding.EncodeToString([]byte(text)),
		Base: base,
	})
	if err != nil {
		t.Fatalf("编码请求: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/file", bytes.NewReader(body))
	req.Header.Set("X-Reassay", "1")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

// 保存到一个新路径（base 空串）：200、seq 1，链上记录带 actor "human"。
func TestFileSaveCreatesRecord(t *testing.T) {
	server, _ := newTestServer(t)
	rec := saveFile(t, server.Handler(), "new.txt", "hello\n", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("状态 = %d，想要 200：%s", rec.Code, rec.Body.String())
	}
	var got fileSaveResponse
	decodeJSON(t, rec, &got)
	if got.Seq != 1 || got.Hash == "" || got.Stamp == "" {
		t.Fatalf("回执 = %+v，想要 seq=1 且带 hash/stamp", got)
	}
	if len(got.Changed) != 1 || got.Changed[0] != "new.txt" {
		t.Errorf("changed = %v，想要 [new.txt]", got.Changed)
	}

	records, err := server.k.Chain().Records()
	if err != nil {
		t.Fatalf("读链: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("链上 %d 条记录，想要 1", len(records))
	}
	if records[0].Actor != string(kernel.ActorHuman) {
		t.Errorf("actor = %q，想要 %q", records[0].Actor, kernel.ActorHuman)
	}
	if records[0].Cmd != "保存 new.txt" {
		t.Errorf("cmd = %q，想要 %q", records[0].Cmd, "保存 new.txt")
	}
}

// 读回 digest 再保存：成功，且链尾前向指令是最小差异 fs.splice，不是整文件重写。
func TestFileSaveUsesSplice(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()
	if rec := saveFile(t, handler, "a.txt", "hello world\n", ""); rec.Code != http.StatusOK {
		t.Fatalf("首次保存状态 = %d：%s", rec.Code, rec.Body.String())
	}

	read := get(t, handler, "/api/file?path=a.txt")
	if read.Code != http.StatusOK {
		t.Fatalf("读回状态 = %d", read.Code)
	}
	var file fileResponse
	decodeJSON(t, read, &file)
	if file.Digest == "" {
		t.Fatal("GET /api/file 必须返回 digest")
	}
	if file.Digest != kernel.Digest([]byte("hello world\n")) {
		t.Errorf("digest = %q，与内容不符", file.Digest)
	}

	rec := saveFile(t, handler, "a.txt", "hello brave world\n", file.Digest)
	if rec.Code != http.StatusOK {
		t.Fatalf("第二次保存状态 = %d：%s", rec.Code, rec.Body.String())
	}
	var got fileSaveResponse
	decodeJSON(t, rec, &got)
	if got.Seq != 2 {
		t.Fatalf("第二次 seq = %d，想要 2", got.Seq)
	}

	records, err := server.k.Chain().Records()
	if err != nil {
		t.Fatalf("读链: %v", err)
	}
	last := records[len(records)-1]
	if len(last.Pairs) != 1 || last.Pairs[0].Forward.Kind != world.KindSplice {
		t.Fatalf("链尾指令 = %+v，想要一条 fs.splice", last.Pairs)
	}
}

// 过期的 base：409「版本冲突」，链长度不变，世界内容不变。
func TestFileSaveConflictKeepsChain(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()
	if rec := saveFile(t, handler, "a.txt", "v1", ""); rec.Code != http.StatusOK {
		t.Fatalf("首次保存状态 = %d", rec.Code)
	}
	before, err := server.k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}

	rec := saveFile(t, handler, "a.txt", "v2", kernel.Digest([]byte("stale")))
	if rec.Code != http.StatusConflict {
		t.Fatalf("状态 = %d，想要 409：%s", rec.Code, rec.Body.String())
	}
	var body map[string]string
	decodeJSON(t, rec, &body)
	if body["error"] != "版本冲突" {
		t.Errorf("error = %q，想要 版本冲突", body["error"])
	}

	after, err := server.k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) {
		t.Fatalf("冲突后链长度 = %d，想要 %d", len(after), len(before))
	}

	read := get(t, handler, "/api/file?path=a.txt")
	var file fileResponse
	decodeJSON(t, read, &file)
	if file.Content != "v1" {
		t.Errorf("冲突后内容 = %q，想要 v1", file.Content)
	}
}

// 内容与磁盘完全一致：kernel 不产生记录，端点回 seq=0，链不增。
func TestFileSaveNoOp(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()
	if rec := saveFile(t, handler, "a.txt", "same", ""); rec.Code != http.StatusOK {
		t.Fatalf("首次保存状态 = %d", rec.Code)
	}

	rec := saveFile(t, handler, "a.txt", "same", kernel.Digest([]byte("same")))
	if rec.Code != http.StatusOK {
		t.Fatalf("无改动保存状态 = %d：%s", rec.Code, rec.Body.String())
	}
	var got fileSaveResponse
	decodeJSON(t, rec, &got)
	if got.Seq != 0 || got.Hash != "" {
		t.Fatalf("回执 = %+v，想要 seq=0 且无 hash", got)
	}
	records, err := server.k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("无改动保存后链上 %d 条，想要 1", len(records))
	}
}

// 写端点的守卫：没有 X-Reassay 头 403；GET /api/file 仍然可用且带 digest；
// OPTIONS 不被接受（预检过不去）。
func TestFileSaveGuards(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()
	if rec := saveFile(t, handler, "a.txt", "hello", ""); rec.Code != http.StatusOK {
		t.Fatalf("首次保存状态 = %d", rec.Code)
	}

	body, err := json.Marshal(fileSaveRequest{
		Path: "a.txt",
		Text: base64.StdEncoding.EncodeToString([]byte("x")),
		Base: kernel.Digest([]byte("hello")),
	})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/file", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("缺 X-Reassay 状态 = %d，想要 403", rec.Code)
	}

	rec = get(t, handler, "/api/file?path=a.txt")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/file 状态 = %d，想要 200", rec.Code)
	}
	var file fileResponse
	decodeJSON(t, rec, &file)
	if file.Content != "hello" || file.Digest == "" {
		t.Errorf("GET /api/file = %+v，想要内容与 digest", file)
	}

	req = httptest.NewRequest(http.MethodOptions, "/api/file", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("OPTIONS 状态 = %d，想要 405", rec.Code)
	}
}
