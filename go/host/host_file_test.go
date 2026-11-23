package host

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

func postFileJSON(t *testing.T, handler http.Handler, target string, payload any) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("编码请求: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, target, bytes.NewReader(body))
	req.Header.Set("X-Reassay", "1")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestFileRename(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()
	if rec := saveFile(t, handler, "a.txt", "hello", ""); rec.Code != http.StatusOK {
		t.Fatalf("准备文件状态 = %d", rec.Code)
	}
	rec := postFileJSON(t, handler, "/api/file/rename", fileRenameRequest{From: "a.txt", To: "dir/b.txt"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("缺失父目录状态 = %d，想要 400：%s", rec.Code, rec.Body.String())
	}
	rec = postFileJSON(t, handler, "/api/file/rename", fileRenameRequest{From: "a.txt", To: "b.txt"})
	if rec.Code != http.StatusOK {
		t.Fatalf("重命名状态 = %d，想要 200：%s", rec.Code, rec.Body.String())
	}
	var got fileSaveResponse
	decodeJSON(t, rec, &got)
	if got.Seq != 2 || got.Hash == "" || got.Stamp == "" {
		t.Fatalf("回执 = %+v，想要 seq=2 且带 hash/stamp", got)
	}
	read := get(t, handler, "/api/file?path=b.txt")
	if read.Code != http.StatusOK {
		t.Fatalf("读新路径状态 = %d", read.Code)
	}
	var file fileResponse
	decodeJSON(t, read, &file)
	if file.Content != "hello" {
		t.Fatalf("新路径内容 = %q", file.Content)
	}
	if old := get(t, handler, "/api/file?path=a.txt"); old.Code != http.StatusNotFound {
		t.Fatalf("旧路径状态 = %d，想要 404", old.Code)
	}
}

func TestFileRenameConflict(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()
	for path, text := range map[string]string{"a.txt": "one", "b.txt": "two"} {
		if rec := saveFile(t, handler, path, text, ""); rec.Code != http.StatusOK {
			t.Fatalf("准备 %s 状态 = %d", path, rec.Code)
		}
	}
	rec := postFileJSON(t, handler, "/api/file/rename", fileRenameRequest{From: "a.txt", To: "b.txt"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("冲突状态 = %d，想要 409：%s", rec.Code, rec.Body.String())
	}
	var body map[string]string
	decodeJSON(t, rec, &body)
	if body["error"] != "目标已存在" {
		t.Errorf("error = %q，想要 目标已存在", body["error"])
	}
	read := get(t, handler, "/api/file?path=b.txt")
	var file fileResponse
	decodeJSON(t, read, &file)
	if file.Content != "two" {
		t.Fatalf("冲突后目标内容 = %q", file.Content)
	}
	if old := get(t, handler, "/api/file?path=a.txt"); old.Code != http.StatusOK {
		t.Fatalf("冲突后源文件状态 = %d，想要 200", old.Code)
	}
}

func TestFileRenameChangesOnlyCase(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()
	if rec := saveFile(t, handler, "a.txt", "hello", ""); rec.Code != http.StatusOK {
		t.Fatalf("准备文件状态 = %d", rec.Code)
	}
	rec := postFileJSON(t, handler, "/api/file/rename", fileRenameRequest{From: "a.txt", To: "A.TXT"})
	if rec.Code != http.StatusOK {
		t.Fatalf("仅改大小写状态 = %d，想要 200：%s", rec.Code, rec.Body.String())
	}
	read := get(t, handler, "/api/file?path=A.TXT")
	if read.Code != http.StatusOK {
		t.Fatalf("新路径状态 = %d，想要 200", read.Code)
	}
	var file fileResponse
	decodeJSON(t, read, &file)
	if file.Content != "hello" {
		t.Fatalf("新路径内容 = %q", file.Content)
	}
	if old := get(t, handler, "/api/file?path=a.txt"); old.Code != http.StatusNotFound {
		t.Fatalf("旧路径状态 = %d，想要 404", old.Code)
	}
}

func TestFileRenameRejectsDirectoryTarget(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()
	if rec := saveFile(t, handler, "a.txt", "hello", ""); rec.Code != http.StatusOK {
		t.Fatalf("准备文件状态 = %d", rec.Code)
	}
	if err := server.k.World().CreateDir("dir"); err != nil {
		t.Fatal(err)
	}
	rec := postFileJSON(t, handler, "/api/file/rename", fileRenameRequest{From: "a.txt", To: "dir"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("目录目标状态 = %d，想要 409：%s", rec.Code, rec.Body.String())
	}
	var body map[string]string
	decodeJSON(t, rec, &body)
	if body["error"] != "目标已存在" {
		t.Errorf("error = %q，想要 目标已存在", body["error"])
	}
	if old := get(t, handler, "/api/file?path=a.txt"); old.Code != http.StatusOK {
		t.Fatalf("失败后源文件状态 = %d，想要 200", old.Code)
	}
}

func TestFileRenameGuards(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()
	if rec := saveFile(t, handler, "a.txt", "hello", ""); rec.Code != http.StatusOK {
		t.Fatalf("准备文件状态 = %d", rec.Code)
	}
	body, err := json.Marshal(fileRenameRequest{From: "a.txt", To: "b.txt"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/file/rename", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("缺 X-Reassay 状态 = %d，想要 403", rec.Code)
	}
	if rec := postFileJSON(t, handler, "/api/file/rename", fileRenameRequest{From: "missing.txt", To: "b.txt"}); rec.Code != http.StatusNotFound {
		t.Fatalf("缺失源状态 = %d，想要 404：%s", rec.Code, rec.Body.String())
	}
	if rec := postFileJSON(t, handler, "/api/file/rename", fileRenameRequest{From: "a.txt", To: "../escape.txt"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("越界目标状态 = %d，想要 400：%s", rec.Code, rec.Body.String())
	}
	if rec := get(t, handler, "/api/file/rename"); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET 状态 = %d，想要 405", rec.Code)
	}
}

func TestFileDelete(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()
	if rec := saveFile(t, handler, "a.txt", "hello", ""); rec.Code != http.StatusOK {
		t.Fatalf("准备文件状态 = %d", rec.Code)
	}
	rec := postFileJSON(t, handler, "/api/file/delete", fileDeleteRequest{Path: "a.txt"})
	if rec.Code != http.StatusOK {
		t.Fatalf("删除状态 = %d，想要 200：%s", rec.Code, rec.Body.String())
	}
	var got fileSaveResponse
	decodeJSON(t, rec, &got)
	if got.Seq != 2 || got.Hash == "" {
		t.Fatalf("回执 = %+v，想要 seq=2 且带 hash", got)
	}
	if read := get(t, handler, "/api/file?path=a.txt"); read.Code != http.StatusNotFound {
		t.Fatalf("删除后 GET 状态 = %d，想要 404", read.Code)
	}
	if !server.k.World().IsHidden("a.txt") {
		t.Fatal("删除后文件不在隐藏区")
	}
	records, err := server.k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	last := records[len(records)-1]
	if len(last.Pairs) != 1 || last.Pairs[0].Forward.Kind != world.KindRm {
		t.Fatalf("链尾 = %+v，想要一条 fs.rm", last.Pairs)
	}
	if last.Pairs[0].Inverse.Kind != world.KindRmUndo {
		t.Fatalf("逆元 = %s，想要 %s", last.Pairs[0].Inverse.Kind, world.KindRmUndo)
	}
	if rec := saveFile(t, handler, "a.txt", "again", ""); rec.Code != http.StatusOK {
		t.Fatalf("删除后重建状态 = %d，想要 200：%s", rec.Code, rec.Body.String())
	}
	if read := get(t, handler, "/api/file?path=a.txt"); read.Code != http.StatusOK {
		t.Fatalf("重建后 GET 状态 = %d，想要 200", read.Code)
	}
	if server.k.World().IsHidden("a.txt") {
		t.Fatal("重建后文件仍留在隐藏区")
	}
}

func TestFileDeleteGuards(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()
	if rec := saveFile(t, handler, "a.txt", "hello", ""); rec.Code != http.StatusOK {
		t.Fatalf("准备文件状态 = %d", rec.Code)
	}
	body, err := json.Marshal(fileDeleteRequest{Path: "a.txt"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/file/delete", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("缺 X-Reassay 状态 = %d，想要 403", rec.Code)
	}
	if rec := postFileJSON(t, handler, "/api/file/delete", fileDeleteRequest{Path: "missing.txt"}); rec.Code != http.StatusNotFound {
		t.Fatalf("缺失文件状态 = %d，想要 404：%s", rec.Code, rec.Body.String())
	}
	if rec := postFileJSON(t, handler, "/api/file/delete", fileDeleteRequest{Path: "../escape.txt"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("越界路径状态 = %d，想要 400：%s", rec.Code, rec.Body.String())
	}
	if rec := get(t, handler, "/api/file/delete"); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET 状态 = %d，想要 405", rec.Code)
	}
}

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
