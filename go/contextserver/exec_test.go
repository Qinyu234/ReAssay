package contextserver_test

// /v1/exec 的测试：真世界 + 真链 + 真 SQLite，只有 modelserver 是假的。
//
// 假货说 modelserver 的 JSON 协议（/v1/chat 一次一整个回执），按轮次回放：
// 先给工具调用，再给最终文本。不碰真模型、不联网。
//
// 链与会话的断言一律重新打开再读，不拿 HTTP 回应当证据：回应是调用方
// 看到的，账要能从落盘状态里重新算出来。

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"reassay/contextserver"
	"reassay/modelserver"
	"reassay/store"
	"reassay/world"
)

// fakeModel 是一个按轮次回放的 modelserver。
type fakeModel struct {
	srv  *httptest.Server
	mu   sync.Mutex
	hits int
	got  []modelserver.ChatRequest
	// rounds 按请求次数取；用完之后重复最后一轮（max_steps 测试需要
	// 「一直要工具」）。
	rounds []modelserver.ChatResponse
}

func newFakeModel(t *testing.T, rounds ...modelserver.ChatResponse) *fakeModel {
	t.Helper()
	if len(rounds) == 0 {
		rounds = []modelserver.ChatResponse{{Text: "做完了。"}}
	}
	f := &fakeModel{rounds: rounds}
	f.srv = httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeModel) handle(w http.ResponseWriter, r *http.Request) {
	var req modelserver.ChatRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	f.mu.Lock()
	index := f.hits
	f.hits++
	f.got = append(f.got, req)
	if index >= len(f.rounds) {
		index = len(f.rounds) - 1
	}
	reply := f.rounds[index]
	f.mu.Unlock()
	reply.ID = req.ID
	// 像真 modelserver 一样每次调用都有用量：exec 要把它加起来记进会话。
	if reply.Usage.Input == 0 && reply.Usage.Output == 0 {
		reply.Usage = modelserver.Usage{Input: 10, Output: 5}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(reply)
}

func (f *fakeModel) url() string { return f.srv.URL }

func (f *fakeModel) requests() []modelserver.ChatRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]modelserver.ChatRequest(nil), f.got...)
}

// execReply 是测试关心的回应字段。
type execReply struct {
	Session    string `json:"session"`
	Text       string `json:"text"`
	Steps      int    `json:"steps"`
	Stopped    string `json:"stopped"`
	Records    int    `json:"records"`
	Reads      int    `json:"reads"`
	Executions []struct {
		Call   string `json:"call"`
		Tool   string `json:"tool"`
		Exit   int    `json:"exit"`
		FsSeq  int64  `json:"fs_seq"`
		Output string `json:"output"`
	} `json:"executions"`
	Usage struct {
		Input  int `json:"input"`
		Output int `json:"output"`
	} `json:"usage"`
	Ms int `json:"ms"`
}

// withModel 把假 modelserver 接进 fixture。
func withModel(fake *fakeModel) func(*contextserver.Config) {
	return func(cfg *contextserver.Config) {
		cfg.ModelURL = fake.url()
		cfg.ModelToken = "model-token"
		cfg.Provider = "fake"
		cfg.Model = "fake-1"
	}
}

// exec 走一次 POST /v1/exec。
func (f *fixture) exec(t *testing.T, body string) (*http.Response, []byte) {
	t.Helper()
	return f.do(t, http.MethodPost, "/v1/exec", f.server.Token(), strings.NewReader(body))
}

// execBody 拼请求。provider/model 留空，验证默认值。
func execBody(session, prompt string, maxSteps int) string {
	payload := map[string]any{
		"session": session,
		"prompt":  prompt,
	}
	if maxSteps > 0 {
		payload["max_steps"] = maxSteps
	}
	raw, _ := json.Marshal(payload)
	return string(raw)
}

func decodeExec(t *testing.T, raw []byte) execReply {
	t.Helper()
	var reply execReply
	if err := json.Unmarshal(raw, &reply); err != nil {
		t.Fatalf("exec 回应读不出来：%v（%s）", err, raw)
	}
	return reply
}

// files 重开会话库，拿落盘的事件。
func (f *fixture) files(t *testing.T) *store.Session {
	t.Helper()
	session, err := f.store.Load(f.session.ID())
	if err != nil {
		t.Fatalf("重载会话：%v", err)
	}
	return session
}

// records 重开链，拿落盘的记录。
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

func TestExecWritesThroughTheDoor(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-01", Name: "bash", Arguments: `{"command":"echo two > a.txt"}`,
		}}},
		modelserver.ChatResponse{Text: "改好了。"},
	)
	f := newFixtureWith(t, withModel(fake))

	response, raw := f.exec(t, execBody(f.session.ID(), "用 bash 把 a.txt 改成 two", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	reply := decodeExec(t, raw)
	if reply.Stopped != "done" || reply.Steps != 2 {
		t.Fatalf("stopped=%q steps=%d", reply.Stopped, reply.Steps)
	}
	if reply.Text != "改好了。" {
		t.Fatalf("text = %q", reply.Text)
	}
	if reply.Records != 1 {
		t.Fatalf("records = %d，期望 1", reply.Records)
	}
	if len(reply.Executions) != 1 || reply.Executions[0].Tool != "bash" || reply.Executions[0].Exit != 0 {
		t.Fatalf("executed = %+v", reply.Executions)
	}
	if reply.Usage.Input == 0 || reply.Usage.Output == 0 {
		t.Fatalf("用量没记：%+v", reply.Usage)
	}

	// 文件真的变了：执行经 filesystem 落了盘。
	content, err := os.ReadFile(filepath.Join(f.root, "a.txt"))
	if err != nil {
		t.Fatalf("读文件：%v", err)
	}
	if string(content) != "two\n" {
		t.Fatalf("a.txt = %q，期望 two\\n", content)
	}

	// 链上恰好一条记录，带 actor。
	records := f.records(t)
	if len(records) != 1 {
		t.Fatalf("链上有 %d 条记录，期望 1 条", len(records))
	}
	if records[0].Actor != "model" {
		t.Fatalf("链记录的 actor = %q，期望 model", records[0].Actor)
	}

	// 会话里的工具事件带着链指针。
	session := f.files(t)
	var tool *store.Event
	for index := range session.Events {
		if session.Events[index].Role == "tool" && session.Events[index].ToolCallID == "call-01" {
			tool = &session.Events[index]
			break
		}
	}
	if tool == nil {
		t.Fatalf("会话里没有 call-01 的 tool 事件：%+v", session.Events)
	}
	if tool.FsSeq != records[0].Seq {
		t.Fatalf("tool.FsSeq = %d，链记录是 %d", tool.FsSeq, records[0].Seq)
	}

	// 下一次推导要看得见它改过 a.txt。
	context := f.context(t, "")
	found := false
	for _, change := range context.Changed {
		if change.Path == "a.txt" {
			found = true
		}
	}
	if !found {
		t.Fatalf("上下文里没有 a.txt：%+v", context.Changed)
	}

	// 第一次请求的 system 就是从会话推导出的上下文，历史里有 prompt。
	requests := fake.requests()
	if len(requests) != 2 {
		t.Fatalf("模型被调了 %d 次，期望 2 次", len(requests))
	}
	if !strings.Contains(requests[0].System, "用 bash 把 a.txt 改成 two") {
		t.Fatalf("system 里没有目标：\n%s", requests[0].System)
	}
	if requests[0].Messages[len(requests[0].Messages)-1].Text != "用 bash 把 a.txt 改成 two" {
		t.Fatalf("历史最后一条不是这次 prompt：%+v", requests[0].Messages)
	}
	if len(requests[1].Messages) < 2 || requests[1].Messages[len(requests[1].Messages)-1].Role != "tool" {
		t.Fatalf("第二步没把工具结果接回去：%+v", requests[1].Messages)
	}
}

func TestExecReadIsRecordedOnReaderSide(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-read", Name: "read", Arguments: `{"path":"a.txt"}`,
		}}},
		modelserver.ChatResponse{Text: "看过了。"},
	)
	f := newFixtureWith(t, withModel(fake))

	response, raw := f.exec(t, execBody(f.session.ID(), "先读 a.txt", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	reply := decodeExec(t, raw)
	if reply.Reads != 1 {
		t.Fatalf("reads = %d，期望 1", reply.Reads)
	}
	if reply.Records != 0 {
		t.Fatalf("读不该写链：records = %d", reply.Records)
	}

	// 链是空的：读不改世界。
	if records := f.records(t); len(records) != 0 {
		t.Fatalf("链上有 %d 条记录，期望 0 条：%+v", len(records), records)
	}

	// 会话里恰好一条读，摘要由世界现算。
	session := f.files(t)
	var reads []store.ReadRef
	for _, event := range session.Events {
		if event.Type == "read" && event.Read != nil {
			reads = append(reads, *event.Read)
		}
	}
	if len(reads) != 1 {
		t.Fatalf("会话里有 %d 条读记录，期望 1 条", len(reads))
	}
	content, err := os.ReadFile(filepath.Join(f.root, "a.txt"))
	if err != nil {
		t.Fatalf("读文件：%v", err)
	}
	want := world.DigestOf(content)
	if reads[0].Path != "a.txt" || reads[0].Digest != want {
		t.Fatalf("读记录 = %+v，期望 a.txt @ %s", reads[0], want)
	}
	if reads[0].Call != "call-read" {
		t.Fatalf("读记录没补上 call id：%+v", reads[0])
	}
}

func TestExecStopsAtMaxSteps(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
		ID: "call-again", Name: "read", Arguments: `{"path":"a.txt"}`,
	}}})
	f := newFixtureWith(t, withModel(fake))

	response, raw := f.exec(t, execBody(f.session.ID(), "一直读", 2))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	reply := decodeExec(t, raw)
	if reply.Stopped != "max_steps" {
		t.Fatalf("stopped = %q，期望 max_steps", reply.Stopped)
	}
	if reply.Steps != 2 {
		t.Fatalf("steps = %d，期望 2", reply.Steps)
	}

	session := f.files(t)
	toolEvents := 0
	for _, event := range session.Events {
		if event.Role == "tool" {
			toolEvents++
		}
	}
	if toolEvents != 2 {
		t.Fatalf("会话里有 %d 条 tool 事件，期望 2 条", toolEvents)
	}
}

func TestExecWithoutModelIs503(t *testing.T) {
	f := newFixture(t)

	response, raw := f.exec(t, execBody(f.session.ID(), "改吧", 0))
	if response.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("状态码 %d，期望 503：%s", response.StatusCode, raw)
	}
	message := string(raw)
	if !strings.Contains(message, "modelserver") || !strings.Contains(message, "-model") {
		t.Fatalf("拒绝理由没告诉运维怎么配：%s", message)
	}
}

func TestExecRequiresAuth(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "不用做。"})
	f := newFixtureWith(t, withModel(fake))
	body := execBody(f.session.ID(), "改吧", 0)

	if response, _ := f.do(t, http.MethodPost, "/v1/exec", "", strings.NewReader(body)); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("不带令牌：状态码 %d，期望 401", response.StatusCode)
	}
	if response, _ := f.do(t, http.MethodPost, "/v1/exec", "wrong", strings.NewReader(body)); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("错令牌：状态码 %d，期望 401", response.StatusCode)
	}
	// 鉴权过了才谈执行：模型一次都不该被调。
	if requests := fake.requests(); len(requests) != 0 {
		t.Fatalf("未授权请求打到了模型 %d 次", len(requests))
	}
}

// 不存在的会话是 404，不是 500，也不是拿空会话跑一轮。
func TestExecMissingSessionIs404(t *testing.T) {
	fake := newFakeModel(t)
	f := newFixtureWith(t, withModel(fake))

	response, raw := f.exec(t, execBody("no-such-session", "改吧", 0))
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("状态码 %d，期望 404：%s", response.StatusCode, raw)
	}
}

// 保证测试里的 fakeModel 确实按模型名字段收到请求（默认值生效）。
func TestExecUsesConfiguredProviderAndModel(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "不用做。"})
	f := newFixtureWith(t, withModel(fake))

	response, raw := f.exec(t, execBody(f.session.ID(), "看看", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	requests := fake.requests()
	if len(requests) != 1 {
		t.Fatalf("模型被调了 %d 次，期望 1 次", len(requests))
	}
	if requests[0].Provider != "fake" || requests[0].Model != "fake-1" {
		t.Fatalf("默认值没生效：%+v", requests[0])
	}
	if requests[0].ID == "" {
		t.Fatal("请求没带幂等 id")
	}
}
