package mcpserver_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"reassay/mcpserver"
	"reassay/modelserver"
	"reassay/store"
	"reassay/world"
)

type fakeModel struct {
	srv    *httptest.Server
	mu     sync.Mutex
	hits   int
	got    []modelserver.ChatRequest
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

type sendReply struct {
	Session    string `json:"session"`
	Text       string `json:"text"`
	Steps      int    `json:"steps"`
	Stopped    string `json:"stopped"`
	Records    int    `json:"records"`
	Reads      int    `json:"reads"`
	Executions []struct {
		Call      string           `json:"call"`
		Tool      string           `json:"tool"`
		Exit      int              `json:"exit"`
		FsSeq     int64            `json:"fs_seq"`
		Output    string           `json:"output"`
		Denied    bool             `json:"denied"`
		Operation *store.Operation `json:"operation"`
	} `json:"executions"`
	Usage struct {
		Input  int `json:"input"`
		Output int `json:"output"`
	} `json:"usage"`
	Price struct {
		Priced       bool    `json:"priced"`
		TableVersion string  `json:"table_version"`
		TotalUSD     float64 `json:"total_usd"`
	} `json:"price"`
	Tps           float64 `json:"tps"`
	TotalTps      float64 `json:"total_tps"`
	Capability    string  `json:"capability"`
	Configuration *struct {
		ID              string   `json:"id"`
		Revision        int64    `json:"revision"`
		Digest          string   `json:"digest"`
		PersonaID       string   `json:"persona_id"`
		PersonaRevision int64    `json:"persona_revision"`
		PersonaDigest   string   `json:"persona_digest"`
		Tools           []string `json:"tools"`
	} `json:"configuration"`
	ContextDigest string `json:"context_digest"`
	Ms            int    `json:"ms"`
}

func withModel(fake *fakeModel) func(*mcpserver.Config) {
	return func(cfg *mcpserver.Config) {
		cfg.ModelURL = fake.url()
		cfg.ModelToken = "model-token"
		cfg.Provider = "fake"
		cfg.Model = "fake-1"
	}
}

func (f *fixture) send(t *testing.T, sessionID, body string) (*http.Response, []byte) {
	t.Helper()
	return f.do(t, http.MethodPost, "/v1/sessions/"+sessionID+"/send", f.server.Token(), strings.NewReader(body))
}

func sendBody(prompt string, maxSteps int) string {
	payload := map[string]any{"prompt": prompt}
	if maxSteps > 0 {
		payload["max_steps"] = maxSteps
	}
	raw, _ := json.Marshal(payload)
	return string(raw)
}

func decodeSend(t *testing.T, raw []byte) sendReply {
	t.Helper()
	var reply sendReply
	if err := json.Unmarshal(raw, &reply); err != nil {
		t.Fatalf("send 回应读不出来：%v（%s）", err, raw)
	}
	return reply
}

func TestSendWritesThroughExecutor(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-01", Name: "bash", Arguments: `{"command":"echo two > a.txt"}`,
		}}},
		modelserver.ChatResponse{Text: "改好了。"},
	)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("用 bash 把 a.txt 改成 two", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if reply.Session != f.session.ID() {
		t.Fatalf("session = %q", reply.Session)
	}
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
		t.Fatalf("executions = %+v", reply.Executions)
	}
	if reply.Usage.Input == 0 || reply.Usage.Output == 0 {
		t.Fatalf("用量没记：%+v", reply.Usage)
	}

	content, err := os.ReadFile(filepath.Join(f.root, "a.txt"))
	if err != nil {
		t.Fatalf("读文件：%v", err)
	}
	if string(content) != "two\n" {
		t.Fatalf("a.txt = %q，期望 two\\n", content)
	}

	records := f.records(t)
	if len(records) != 1 {
		t.Fatalf("链上有 %d 条记录，期望 1 条", len(records))
	}
	if records[0].Actor != "model" {
		t.Fatalf("链记录的 actor = %q，期望 model", records[0].Actor)
	}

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
	if tool.Operation == nil || tool.Operation.Kind != "execute" {
		t.Fatalf("tool 事件没带 operation：%+v", tool.Operation)
	}

	context := f.derive(t, 0)
	found := false
	for _, change := range context.Changed {
		if change.Path == "a.txt" {
			found = true
		}
	}
	if !found {
		t.Fatalf("上下文里没有 a.txt：%+v", context.Changed)
	}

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

func TestSendReadIsRecordedOnReaderSide(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-read", Name: "read", Arguments: `{"path":"a.txt"}`,
		}}},
		modelserver.ChatResponse{Text: "看过了。"},
	)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("先读 a.txt", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if reply.Reads != 1 {
		t.Fatalf("reads = %d，期望 1", reply.Reads)
	}
	if reply.Records != 0 {
		t.Fatalf("读不该写链：records = %d", reply.Records)
	}

	if records := f.records(t); len(records) != 0 {
		t.Fatalf("链上有 %d 条记录，期望 0 条：%+v", len(records), records)
	}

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

func TestSendStopsAtMaxSteps(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
		ID: "call-again", Name: "read", Arguments: `{"path":"a.txt"}`,
	}}})
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("一直读", 2))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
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

func TestSendWithoutModelIs503(t *testing.T) {
	f := newFixture(t)

	response, raw := f.send(t, f.session.ID(), sendBody("改吧", 0))
	if response.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("状态码 %d，期望 503：%s", response.StatusCode, raw)
	}
	message := string(raw)
	if !strings.Contains(message, "modelserver") || !strings.Contains(message, "-model") {
		t.Fatalf("拒绝理由没告诉运维怎么配：%s", message)
	}
}

func TestSendRequiresAuth(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "不用做。"})
	f := newFixtureWith(t, withModel(fake), nil)
	body := sendBody("改吧", 0)
	path := "/v1/sessions/" + f.session.ID() + "/send"

	if response, _ := f.do(t, http.MethodPost, path, "", strings.NewReader(body)); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("不带令牌：状态码 %d，期望 401", response.StatusCode)
	}
	if response, _ := f.do(t, http.MethodPost, path, "wrong", strings.NewReader(body)); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("错令牌：状态码 %d，期望 401", response.StatusCode)
	}
	if requests := fake.requests(); len(requests) != 0 {
		t.Fatalf("未授权请求打到了模型 %d 次", len(requests))
	}
}

func TestSendMissingSessionIs404(t *testing.T) {
	fake := newFakeModel(t)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, "no-such-session", sendBody("改吧", 0))
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("状态码 %d，期望 404：%s", response.StatusCode, raw)
	}
}

func TestSendUsesConfiguredProviderAndModel(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "不用做。"})
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("看看", 0))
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

func withPricedModel(fake *fakeModel, provider, model string) func(*mcpserver.Config) {
	return func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = provider
		cfg.Model = model
	}
}

func finalAssistant(t *testing.T, f *fixture) store.Event {
	t.Helper()
	var last store.Event
	for _, event := range f.files(t).Events {
		if event.Type == "message" && event.Role == "assistant" {
			last = event
		}
	}
	return last
}

func TestSendUnpricedModelMarksFinalAssistantAndResponse(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "做完了。"})
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("看看", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("发送状态码 %d：%s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if reply.Price.Priced || reply.Price.TotalUSD != 0 {
		t.Fatalf("未计价模型报价 = %+v", reply.Price)
	}
	event := finalAssistant(t, f)
	if event.Priced == nil || *event.Priced {
		t.Fatalf("最终 assistant 的 priced = %v，期望 false", event.Priced)
	}
	if event.CostUSD != 0 || event.PriceVersion == "" {
		t.Fatalf("最终 assistant 价格 = cost %v version %q", event.CostUSD, event.PriceVersion)
	}
}

func TestSendPricedModelMarksFinalAssistantAndResponse(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "做完了。"})
	f := newFixtureWith(t, withPricedModel(fake, "openai", "gpt-4o"), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("看看", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("发送状态码 %d：%s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if !reply.Price.Priced || reply.Price.TotalUSD <= 0 || reply.Price.TableVersion == "" {
		t.Fatalf("计价模型报价 = %+v", reply.Price)
	}
	event := finalAssistant(t, f)
	if event.Priced == nil || !*event.Priced || event.CostUSD <= 0 {
		t.Fatalf("最终 assistant 价格 = %+v", event)
	}
}

func TestSendOnlyFinalAssistantCarriesUsage(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{
			ToolCalls: []modelserver.ToolCall{{ID: "call-read", Name: "read", Arguments: `{"path":"a.txt"}`}},
			Usage:     modelserver.Usage{Input: 10, Output: 3, Reasoning: 2}, Ms: 100, TTFTMs: 20,
		},
		modelserver.ChatResponse{
			Text: "看完了。", Usage: modelserver.Usage{Input: 20, Output: 7, Reasoning: 4},
			Ms: 200, TTFTMs: 30,
		},
	)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("先读 a.txt", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("发送状态码 %d：%s", response.StatusCode, raw)
	}
	events := f.files(t).Events
	final := store.Event{}
	assistants := 0
	for _, event := range events {
		if event.Type == "message" && event.Role == "assistant" {
			assistants++
			final = event
			if event.Output == 0 && (event.Input != 0 || event.CostUSD != 0 || event.Reasoning != 0) {
				t.Fatalf("中间 assistant 事件带了用量：%+v", event)
			}
		}
		if event.Type == "tool" && (event.Input != 0 || event.Output != 0 || event.CostUSD != 0 || event.Reasoning != 0) {
			t.Fatalf("tool 事件带了用量：%+v", event)
		}
	}
	if assistants != 2 {
		t.Fatalf("assistant 事件数 = %d", assistants)
	}
	if final.Input != 30 || final.Output != 10 || final.Reasoning != 6 {
		t.Fatalf("最终 assistant 用量 = %+v", final)
	}
	if final.Ms != 300 || final.TTFTMs != 50 {
		t.Fatalf("最终 assistant 模型耗时 = ms %d ttft %d，期望 300/50", final.Ms, final.TTFTMs)
	}
}

func TestSendTPSUsesModelCallTime(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{
			ToolCalls: []modelserver.ToolCall{{ID: "call-read", Name: "read", Arguments: `{"path":"a.txt"}`}},
			Usage:     modelserver.Usage{Input: 10, Output: 10}, Ms: 100, TTFTMs: 20,
		},
		modelserver.ChatResponse{
			Text: "看完了。", Usage: modelserver.Usage{Input: 20, Output: 20}, Ms: 200, TTFTMs: 30,
		},
	)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("先读 a.txt", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("发送状态码 %d：%s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if reply.TotalTps < 99.9 || reply.TotalTps > 100.1 || reply.Tps < 119.9 || reply.Tps > 120.1 {
		t.Fatalf("TPS = %v / %v，期望 120 / 100", reply.Tps, reply.TotalTps)
	}
}
