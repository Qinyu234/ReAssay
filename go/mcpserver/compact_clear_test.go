package mcpserver_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"reassay/mcpserver"
	"reassay/modelserver"
	"reassay/store"
)

type compactReply struct {
	Session  string `json:"session"`
	FromSeq  int64  `json:"from_seq"`
	ToSeq    int64  `json:"to_seq"`
	Summary  string `json:"summary"`
	Warning  string `json:"warning"`
	KeepLast int    `json:"keep_last"`
	Usage    struct {
		Input  int `json:"input"`
		Output int `json:"output"`
	} `json:"usage"`
	Tps      float64 `json:"tps"`
	TotalTps float64 `json:"total_tps"`
	Price    struct {
		Priced       bool    `json:"priced"`
		TableVersion string  `json:"table_version"`
		TotalUSD     float64 `json:"total_usd"`
	} `json:"price"`
}

type clearReply struct {
	ID      string `json:"id"`
	Cleared bool   `json:"cleared"`
	Killed  bool   `json:"killed"`
	Already bool   `json:"already"`
}

func TestCompactWritesBoundaryAndNextSendUsesSummary(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{Text: "压缩摘要：改过 a.txt。"},
		modelserver.ChatResponse{Text: "按摘要继续。"},
	)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.do(t, http.MethodPost, "/v1/sessions/"+f.session.ID()+"/compact",
		f.server.Token(), strings.NewReader(`{"keep_last":0}`))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("压缩状态码 %d：%s", response.StatusCode, raw)
	}
	var compacted compactReply
	decodeJSON(t, raw, &compacted)
	if compacted.Summary != "压缩摘要：改过 a.txt。" {
		t.Fatalf("摘要 = %q", compacted.Summary)
	}
	if compacted.ToSeq < compacted.FromSeq {
		t.Fatalf("压缩范围 = %d..%d", compacted.FromSeq, compacted.ToSeq)
	}
	if compacted.Price.Priced || compacted.Price.TableVersion == "" || compacted.Price.TotalUSD != 0 {
		t.Fatalf("压缩报价 = %+v", compacted.Price)
	}

	events := f.files(t).Events
	var boundary *store.Event
	for index := range events {
		if events[index].Type == "compact" {
			boundary = &events[index]
		}
	}
	if boundary == nil || boundary.Compact == nil {
		t.Fatalf("没写 compact 事件：%+v", events)
	}
	if boundary.Compact.Summary != compacted.Summary || boundary.Compact.ToSeq != int(compacted.ToSeq) {
		t.Fatalf("compact 事件 = %+v", boundary.Compact)
	}

	response, raw = f.send(t, f.session.ID(), sendBody("继续", 1))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("发送状态码 %d：%s", response.StatusCode, raw)
	}
	requests := fake.requests()
	if len(requests) != 2 {
		t.Fatalf("模型被调了 %d 次，期望压缩 + 发送两次", len(requests))
	}
	summary := "压缩摘要：改过 a.txt。"
	if strings.Count(requests[1].System, summary) != 1 {
		t.Fatalf("压缩后的 system 应恰好带一次摘要：\n%s", requests[1].System)
	}
	tailSeen := false
	for _, message := range requests[1].Messages {
		if strings.Contains(message.Text, summary) || strings.Contains(message.Text, "较早对话的摘要：") {
			t.Fatalf("摘要不该再作为消息注入：%+v", requests[1].Messages)
		}
		if strings.Contains(message.Text, "继续") {
			tailSeen = true
		}
		if strings.Contains(message.Text, "把 a.txt 改对") {
			t.Fatalf("压缩后仍然带旧历史：%+v", requests[1].Messages)
		}
	}
	if !tailSeen {
		t.Fatalf("压缩后消息 = %+v，期望包含尾部消息", requests[1].Messages)
	}
}

func TestCompactWithoutHistoryIs400(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "不该跑到这里。"})
	f := newFixtureWith(t, withModel(fake), nil)
	response, raw := f.do(t, http.MethodPost, "/v1/sessions/"+f.session.ID()+"/compact",
		f.server.Token(), strings.NewReader(`{}`))
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("状态码 %d，期望 400：%s", response.StatusCode, raw)
	}
	if len(fake.requests()) != 0 {
		t.Fatal("没有历史不该调用模型")
	}
}

func TestCompactFallsBackWhenModelFails(t *testing.T) {
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "坏了", http.StatusInternalServerError)
	}))
	t.Cleanup(broken.Close)
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		cfg.ModelURL = broken.URL
		cfg.ModelToken = "model-token"
		cfg.Provider = "fake"
		cfg.Model = "fake-1"
	}, nil)

	response, raw := f.do(t, http.MethodPost, "/v1/sessions/"+f.session.ID()+"/compact",
		f.server.Token(), strings.NewReader(`{"keep_last":0}`))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("模型失败时压缩状态码 %d：%s", response.StatusCode, raw)
	}
	var compacted compactReply
	decodeJSON(t, raw, &compacted)
	if compacted.Warning == "" || !strings.Contains(compacted.Warning, "模型压缩失败") {
		t.Fatalf("缺少回退警告：%+v", compacted)
	}
	if strings.TrimSpace(compacted.Summary) == "" {
		t.Fatal("回退摘要为空")
	}
}

func TestClearKillsSessionAndIsIdempotent(t *testing.T) {
	f := newFixture(t)
	path := "/v1/sessions/" + f.session.ID() + "/clear"
	response, raw := f.do(t, http.MethodPost, path, f.server.Token(), strings.NewReader(`{"reason":"收工"}`))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("清空状态码 %d：%s", response.StatusCode, raw)
	}
	var cleared clearReply
	decodeJSON(t, raw, &cleared)
	if !cleared.Cleared || !cleared.Killed || cleared.Already || cleared.ID != f.session.ID() {
		t.Fatalf("清空回应 = %+v", cleared)
	}

	response, raw = f.do(t, http.MethodPost, path, f.server.Token(), nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("重复清空状态码 %d：%s", response.StatusCode, raw)
	}
	decodeJSON(t, raw, &cleared)
	if !cleared.Already || !cleared.Killed {
		t.Fatalf("重复清空回应 = %+v", cleared)
	}

	response, raw = f.send(t, f.session.ID(), sendBody("还能跑吗", 1))
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("清空后发送状态码 %d，期望 409：%s", response.StatusCode, raw)
	}
}

func TestSendSubagentPublishesSpawnAndResult(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-sub", Name: "subagent",
			Arguments: `{"prompt":"查一下 a.txt","persona":"review"}`,
		}}},
		modelserver.ChatResponse{Text: "子代理答完了。"},
		modelserver.ChatResponse{Text: "父代理收尾。"},
	)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("派个子代理", 3))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("发送状态码 %d：%s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if len(reply.Executions) != 1 || reply.Executions[0].Tool != "subagent" || reply.Executions[0].Exit != 0 {
		t.Fatalf("子代理执行 = %+v", reply.Executions)
	}

	events := f.files(t).Events
	var spawn, result *store.Event
	childID := ""
	for index := range events {
		switch events[index].Type {
		case "spawn":
			spawn = &events[index]
			childID = events[index].Child
		case "result":
			result = &events[index]
			childID = events[index].Child
		}
	}
	if spawn == nil || result == nil {
		t.Fatalf("没写 spawn/result 事件：%+v", events)
	}
	if spawn.Child == "" || spawn.Depth != 1 || spawn.Persona != "review" {
		t.Fatalf("spawn 事件 = %+v", spawn)
	}
	if spawn.Child != childID || result.Child != childID {
		t.Fatalf("spawn/result 子会话对不上：%+v / %+v", spawn, result)
	}
	child, err := f.store.Load(childID)
	if err != nil {
		t.Fatalf("读子会话：%v", err)
	}
	if child.Header.Parent != f.session.ID() || child.Header.Depth != 1 {
		t.Fatalf("子会话头 = %+v", child.Header)
	}
	if result.Output != 0 || result.CostUSD != 0 || result.Input != 0 {
		t.Fatalf("result 事件不应复制子代理用量：%+v", result)
	}
	if reply.Usage.Output <= 0 {
		t.Fatalf("父响应没汇总子代理用量：%+v", reply.Usage)
	}
	lastAssistant := store.Event{}
	for _, event := range events {
		if event.Type == "message" && event.Role == "assistant" {
			lastAssistant = event
		}
	}
	if lastAssistant.Output <= 0 || lastAssistant.CostUSD != 0 || lastAssistant.Priced == nil || *lastAssistant.Priced {
		t.Fatalf("父最终 assistant 事件 = %+v", lastAssistant)
	}
}

func TestSendSubagentDepthLimitHidesTool(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "到头了。"})
	f := newFixtureWith(t, withModel(fake), nil)

	child, err := f.store.CreateChild(f.root, "fake", "fake-1", f.session.ID(), 2)
	if err != nil {
		t.Fatalf("建深层子会话：%v", err)
	}
	if err := child.Append(store.Event{Role: "user", Content: "走到最深处"}); err != nil {
		t.Fatalf("写深层消息：%v", err)
	}
	payload := map[string]any{"prompt": "最深处", "max_steps": 1}
	raw, _ := json.Marshal(payload)
	response, body := f.send(t, child.ID(), string(raw))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("深层发送状态码 %d：%s", response.StatusCode, body)
	}
	requests := fake.requests()
	if len(requests) == 0 {
		t.Fatal("模型没被调用")
	}
	for _, tool := range requests[0].Tools {
		if tool.Name == "subagent" {
			t.Fatalf("深度 2 不该再广告 subagent：%+v", requests[0].Tools)
		}
	}
}

func TestCompactWithoutModelFallsBackDeterministically(t *testing.T) {
	f := newFixture(t)
	if err := f.session.Append(store.Event{Type: "message", Role: "user", Content: "改 a.txt"}); err != nil {
		t.Fatalf("写历史失败：%v", err)
	}

	response, raw := f.do(t, http.MethodPost, "/v1/sessions/"+f.session.ID()+"/compact",
		f.server.Token(), strings.NewReader(`{"keep_last":0}`))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("离线压缩状态码 %d：%s", response.StatusCode, raw)
	}
	var compacted compactReply
	decodeJSON(t, raw, &compacted)
	if compacted.Summary == "" || !strings.Contains(compacted.Warning, "modelserver") {
		t.Fatalf("离线压缩 = 摘要 %q，警告 %q", compacted.Summary, compacted.Warning)
	}
	if compacted.Usage.Input != 0 || compacted.Usage.Output != 0 || compacted.Price.TotalUSD != 0 {
		t.Fatalf("离线压缩用量 = %+v，价格 = %+v", compacted.Usage, compacted.Price)
	}
	events := f.files(t).Events
	var compactEvent *store.Event
	for index := range events {
		if events[index].Type == "compact" {
			compactEvent = &events[index]
		}
	}
	if compactEvent == nil || compactEvent.Priced == nil || *compactEvent.Priced {
		t.Fatalf("离线 compact 事件 = %+v", compactEvent)
	}
}

func TestSecondCompactKeepsFirstSummary(t *testing.T) {
	const first = "第一段摘要：改过 a.txt。"
	const second = "第二段摘要：第一段摘要：改过 a.txt，并继续。"
	fake := newFakeModel(t,
		modelserver.ChatResponse{Text: first},
		modelserver.ChatResponse{Text: "按第一段继续。"},
		modelserver.ChatResponse{Text: second},
		modelserver.ChatResponse{Text: "按第二段继续。"},
	)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.do(t, http.MethodPost, "/v1/sessions/"+f.session.ID()+"/compact",
		f.server.Token(), strings.NewReader(`{"keep_last":0}`))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("第一次压缩状态码 %d：%s", response.StatusCode, raw)
	}
	response, raw = f.send(t, f.session.ID(), sendBody("继续", 1))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("第一次压缩后发送状态码 %d：%s", response.StatusCode, raw)
	}
	response, raw = f.do(t, http.MethodPost, "/v1/sessions/"+f.session.ID()+"/compact",
		f.server.Token(), strings.NewReader(`{"keep_last":0}`))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("第二次压缩状态码 %d：%s", response.StatusCode, raw)
	}
	var compacted compactReply
	decodeJSON(t, raw, &compacted)
	if compacted.Summary != second {
		t.Fatalf("第二次摘要 = %q，期望 %q", compacted.Summary, second)
	}

	requests := fake.requests()
	if len(requests) != 3 {
		t.Fatalf("模型调用 %d 次，期望 3 次：%+v", len(requests), requests)
	}
	if len(requests[2].Messages) != 1 || !strings.Contains(requests[2].Messages[0].Text, first) {
		t.Fatalf("第二次压缩请求丢了第一段摘要：%+v", requests[2].Messages)
	}

	response, raw = f.send(t, f.session.ID(), sendBody("再继续", 1))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("第二次压缩后发送状态码 %d：%s", response.StatusCode, raw)
	}
	requests = fake.requests()
	if len(requests) != 4 {
		t.Fatalf("最终模型调用 %d 次，期望 4 次", len(requests))
	}
	final := requests[3]
	if strings.Count(final.System, second) != 1 {
		t.Fatalf("第二次压缩后的 system 应恰好带一次第二段摘要：\n%s", final.System)
	}
	tailSeen := false
	for _, message := range final.Messages {
		if strings.Contains(message.Text, second) || strings.Contains(message.Text, first) ||
			strings.Contains(message.Text, "较早对话的摘要：") {
			t.Fatalf("摘要不该再作为消息注入：%+v", final.Messages)
		}
		if strings.Contains(message.Text, "再继续") {
			tailSeen = true
		}
		if strings.Contains(message.Text, "把 a.txt 改对") {
			t.Fatalf("第二次压缩后仍然带旧历史：%+v", final.Messages)
		}
	}
	if !tailSeen {
		t.Fatalf("第二次压缩后的消息 = %+v，期望包含尾部消息", final.Messages)
	}
}
