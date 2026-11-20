package llm

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// sse 起一个假厂商，按帧吐 SSE，帧之间隔一点时间好让 TTFT 有区别。
func sse(t *testing.T, frames []string) (*httptest.Server, *capture) {
	t.Helper()
	c := &capture{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.path = r.URL.Path
		c.query = r.URL.RawQuery
		c.header = r.Header.Clone()
		if r.Body != nil {
			c.body, _ = io.ReadAll(r.Body)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fl, _ := w.(http.Flusher)
		for _, f := range frames {
			fmt.Fprint(w, f)
			if fl != nil {
				fl.Flush()
			}
			time.Sleep(20 * time.Millisecond)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, c
}

func streamInto(t *testing.T, provider string, onDelta func(string)) (*Response, error) {
	t.Helper()
	return Stream(context.Background(), client(), Request{
		Provider: provider, Model: "m",
		Messages: []Message{{Role: "user", Text: "在吗"}},
	}, onDelta)
}

// —— openai-chat ——

func TestStreamOpenAIChat(t *testing.T) {
	srv, c := sse(t, []string{
		`data: {"model":"deepseek-flash","choices":[{"delta":{"role":"assistant"}}]}` + "\n\n",
		`data: {"model":"deepseek-flash","choices":[{"delta":{"content":"你"}}]}` + "\n\n",
		`data: {"model":"deepseek-flash","choices":[{"delta":{"content":"好"}}]}` + "\n\n",
		`data: {"choices":[],"usage":{"prompt_tokens":100,"completion_tokens":2,"prompt_tokens_details":{"cached_tokens":64}}}` + "\n\n",
		"data: [DONE]\n\n",
	})
	register(t, "t-oai", srv.URL, OpenAIChat, authBearer)

	var got strings.Builder
	resp, err := streamInto(t, "t-oai", func(d string) { got.WriteString(d) })
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != "你好" || resp.Text != "你好" {
		t.Fatalf("拼起来不对：%q / %q", got.String(), resp.Text)
	}
	if resp.TTFT <= 0 {
		t.Fatal("TTFT 没测到")
	}
	if resp.Usage.Input != 36 || resp.Usage.CacheRead != 64 || resp.Usage.Output != 2 {
		t.Fatalf("用量没对齐：%+v", resp.Usage)
	}

	body := decodeBody(t, c.body)
	if body["stream"] != true {
		t.Fatal("没要求流")
	}
	opts, _ := body["stream_options"].(map[string]any)
	if opts["include_usage"] != true {
		t.Fatal("没要求 include_usage")
	}
	if got := c.header.Get("Accept"); got != "text/event-stream" {
		t.Fatalf("Accept = %q", got)
	}
}

// —— anthropic ——

func TestStreamAnthropic(t *testing.T) {
	srv, c := sse(t, []string{
		"event: message_start\n" + `data: {"type":"message_start","message":{"model":"claude-x","usage":{"input_tokens":12,"cache_read_input_tokens":900}}}` + "\n\n",
		"event: content_block_start\n" + `data: {"type":"content_block_start","index":0}` + "\n\n",
		"event: content_block_delta\n" + `data: {"type":"content_block_delta","delta":{"type":"text_delta","text":"好"}}` + "\n\n",
		"event: content_block_delta\n" + `data: {"type":"content_block_delta","delta":{"type":"text_delta","text":"的"}}` + "\n\n",
		"event: message_delta\n" + `data: {"type":"message_delta","usage":{"output_tokens":3}}` + "\n\n",
		"event: message_stop\n" + `data: {"type":"message_stop"}` + "\n\n",
	})
	register(t, "t-ant", srv.URL, Anthropic, authAnthropic)

	resp, err := streamInto(t, "t-ant", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "好的" {
		t.Fatalf("文本 = %q", resp.Text)
	}
	if resp.Model != "claude-x" {
		t.Fatalf("模型 = %q", resp.Model)
	}
	// 输入在 message_start，输出在 message_delta，两帧各讲一半。
	if resp.Usage.Input != 12 || resp.Usage.CacheRead != 900 || resp.Usage.Output != 3 {
		t.Fatalf("用量没对齐：%+v", resp.Usage)
	}

	body := decodeBody(t, c.body)
	if body["stream"] != true {
		t.Fatal("没要求流")
	}
	if c.header.Get("anthropic-version") == "" {
		t.Fatal("缺 anthropic-version")
	}
}

// 有的代理在 message_delta 里不带 input_tokens，不能把输入清零。
func TestAnthropicDeltaWithoutInputKeepsIt(t *testing.T) {
	srv, _ := sse(t, []string{
		"event: message_start\n" + `data: {"type":"message_start","message":{"usage":{"input_tokens":12,"cache_read_input_tokens":900}}}` + "\n\n",
		"event: content_block_delta\n" + `data: {"type":"content_block_delta","delta":{"type":"text_delta","text":"好"}}` + "\n\n",
		"event: message_delta\n" + `data: {"type":"message_delta","usage":{"output_tokens":3}}` + "\n\n",
	})
	register(t, "t-ant2", srv.URL, Anthropic, authAnthropic)

	resp, err := streamInto(t, "t-ant2", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Usage.Input != 12 {
		t.Fatalf("输入被清零了：%+v", resp.Usage)
	}
}

// —— gemini ——

func TestStreamGemini(t *testing.T) {
	srv, c := sse(t, []string{
		`data: {"modelVersion":"gemini-x","candidates":[{"content":{"parts":[{"text":"想一下","thought":true}]}}]}` + "\n\n",
		`data: {"modelVersion":"gemini-x","candidates":[{"content":{"parts":[{"text":"在"}]}}]}` + "\n\n",
		`data: {"candidates":[{"content":{"parts":[{"text":"的"}]}}],"usageMetadata":{"promptTokenCount":100,"candidatesTokenCount":5,"thoughtsTokenCount":40,"cachedContentTokenCount":64}}` + "\n\n",
	})
	register(t, "t-gem", srv.URL, Gemini, authGoogle)

	resp, err := streamInto(t, "t-gem", nil)
	if err != nil {
		t.Fatal(err)
	}
	// thought 的片段不该混进正文。
	if resp.Text != "在的" {
		t.Fatalf("文本 = %q", resp.Text)
	}
	if !strings.Contains(c.path, ":streamGenerateContent") {
		t.Fatalf("路径 = %q", c.path)
	}
	if c.query != "alt=sse" {
		t.Fatalf("query = %q", c.query)
	}
	// 思考按输出计费，但 candidatesTokenCount 不含它。
	if resp.Usage.Output != 45 {
		t.Fatalf("输出应当含思考：%+v", resp.Usage)
	}
	if resp.Usage.Input != 36 || resp.Usage.CacheRead != 64 {
		t.Fatalf("输入没对齐：%+v", resp.Usage)
	}
}

// —— openai-responses ——

func TestStreamOpenAIResponses(t *testing.T) {
	srv, c := sse(t, []string{
		"event: response.created\n" + `data: {"type":"response.created"}` + "\n\n",
		"event: response.output_text.delta\n" + `data: {"type":"response.output_text.delta","delta":"答"}` + "\n\n",
		"event: response.output_text.delta\n" + `data: {"type":"response.output_text.delta","delta":"案"}` + "\n\n",
		"event: response.completed\n" + `data: {"type":"response.completed","response":{"model":"gpt-x","usage":{"input_tokens":50,"output_tokens":2,"input_tokens_details":{"cached_tokens":32}}}}` + "\n\n",
	})
	register(t, "t-resp", srv.URL, OpenAIResponses, authBearer)

	resp, err := streamInto(t, "t-resp", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "答案" {
		t.Fatalf("文本 = %q", resp.Text)
	}
	if resp.Usage.Input != 18 || resp.Usage.CacheRead != 32 || resp.Usage.Output != 2 {
		t.Fatalf("用量没对齐：%+v", resp.Usage)
	}

	body := decodeBody(t, c.body)
	if body["stream"] != true {
		t.Fatal("没要求流")
	}
}

// —— 失败路径 ——

func TestStreamErrorFrame(t *testing.T) {
	srv, _ := sse(t, []string{`data: {"error":{"message":"限流了"}}` + "\n\n"})
	register(t, "t-err", srv.URL, OpenAIChat, authBearer)

	_, err := streamInto(t, "t-err", nil)
	if err == nil || !strings.Contains(err.Error(), "限流了") {
		t.Fatalf("错误帧被吞了：%v", err)
	}
}

func TestStreamWithoutTextIsAnError(t *testing.T) {
	srv, _ := sse(t, []string{"data: [DONE]\n\n"})
	register(t, "t-empty", srv.URL, OpenAIChat, authBearer)

	if _, err := streamInto(t, "t-empty", nil); err == nil {
		t.Fatal("没有文本却被当成成功")
	}
}

// —— SSE 解析本身 ——

// CRLF、注释行、多行 data、没有空格的分隔符，都要能吃。
func TestReadSSEHandlesRealWorldFraming(t *testing.T) {
	raw := ": keep-alive\r\n" +
		"event: ping\r\n" +
		"data: {\"a\":1}\r\n" +
		"\r\n" +
		"data:line1\n" +
		"data:line2\n" +
		"\n"

	var got []sseEvent
	err := readSSE(strings.NewReader(raw), func(ev sseEvent) error {
		got = append(got, ev)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("应当 2 帧，得到 %d：%+v", len(got), got)
	}
	if got[0].Event != "ping" || got[0].Data != `{"a":1}` {
		t.Fatalf("第一帧不对：%+v", got[0])
	}
	if got[1].Data != "line1\nline2" {
		t.Fatalf("多行 data 拼接不对：%q", got[1].Data)
	}
}

// 只有 \r 的换行也要能切（有些老代理就这样）。
func TestReadSSEWithLoneCarriageReturns(t *testing.T) {
	var got []sseEvent
	err := readSSE(strings.NewReader("data: a\r\rdata: b\r\r"), func(ev sseEvent) error {
		got = append(got, ev)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Data != "a" || got[1].Data != "b" {
		t.Fatalf("得到 %+v", got)
	}
}
