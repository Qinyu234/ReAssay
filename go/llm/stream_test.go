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
		c.header = r.Header.Clone()
		if r.Body != nil {
			raw, _ := io.ReadAll(r.Body)
			c.body = raw
		}

		w.Header().Set("Content-Type", "text/event-stream")
		fl, ok := w.(http.Flusher)
		for _, f := range frames {
			fmt.Fprint(w, f)
			if ok {
				fl.Flush()
			}
			time.Sleep(30 * time.Millisecond)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, c
}

// 流式：文本拼起来、TTFT 有值、usage 从最后一帧读出来。
func TestStreamAssemblesTextAndMeasuresTTFT(t *testing.T) {
	frames := []string{
		`data: {"model":"deepseek-flash","choices":[{"delta":{"role":"assistant"}}]}` + "\n\n",
		`data: {"model":"deepseek-flash","choices":[{"delta":{"content":"你"}}]}` + "\n\n",
		`data: {"model":"deepseek-flash","choices":[{"delta":{"content":"好"}}]}` + "\n\n",
		`data: {"choices":[],"usage":{"prompt_tokens":100,"completion_tokens":2,"prompt_tokens_details":{"cached_tokens":64}}}` + "\n\n",
		"data: [DONE]\n\n",
	}
	srv, _ := sse(t, frames)
	register(t, "test-stream", srv.URL, OpenAIChat, authBearer)

	var got strings.Builder
	resp, err := Stream(context.Background(), client(), Request{
		Provider: "test-stream", Model: "deepseek-flash",
		Messages: []Message{{Role: "user", Text: "在吗"}},
	}, func(d string) { got.WriteString(d) })
	if err != nil {
		t.Fatal(err)
	}

	if got.String() != "你好" || resp.Text != "你好" {
		t.Fatalf("拼起来不对：回调 %q，回应 %q", got.String(), resp.Text)
	}
	if resp.TTFT <= 0 {
		t.Fatal("TTFT 没测到")
	}
	if resp.Usage.Input != 36 || resp.Usage.CacheRead != 64 || resp.Usage.Output != 2 {
		t.Fatalf("用量没对齐：%+v", resp.Usage)
	}
	if resp.Model != "deepseek-flash" {
		t.Fatalf("模型名 = %q", resp.Model)
	}
}

// 请求里必须要求流和用量，否则最后一帧没有 usage。
func TestStreamAsksForUsage(t *testing.T) {
	srv, c := sse(t, []string{
		`data: {"choices":[{"delta":{"content":"x"}}]}` + "\n\n",
		"data: [DONE]\n\n",
	})
	register(t, "test-stream2", srv.URL, OpenAIChat, authBearer)

	if _, err := Stream(context.Background(), client(), Request{
		Provider: "test-stream2", Model: "m",
		Messages: []Message{{Role: "user", Text: "x"}},
	}, nil); err != nil {
		t.Fatal(err)
	}

	body := decodeBody(t, c.body)
	if body["stream"] != true {
		t.Fatalf("没要求流：%v", body["stream"])
	}
	opts, ok := body["stream_options"].(map[string]any)
	if !ok || opts["include_usage"] != true {
		t.Fatalf("没要求 include_usage：%v", body["stream_options"])
	}
	if got := c.header.Get("Accept"); got != "text/event-stream" {
		t.Fatalf("Accept = %q", got)
	}
}

// 流里报错要当错误，不能当成空回答。
func TestStreamErrorFrame(t *testing.T) {
	srv, _ := sse(t, []string{
		`data: {"error":{"message":"限流了"}}` + "\n\n",
	})
	register(t, "test-stream3", srv.URL, OpenAIChat, authBearer)

	_, err := Stream(context.Background(), client(), Request{
		Provider: "test-stream3", Model: "m",
		Messages: []Message{{Role: "user", Text: "x"}},
	}, nil)
	if err == nil || !strings.Contains(err.Error(), "限流了") {
		t.Fatalf("错误帧被吞了：%v", err)
	}
}

// 一帧文本都没有，是错误，不是空回答。
func TestStreamWithoutTextIsAnError(t *testing.T) {
	srv, _ := sse(t, []string{"data: [DONE]\n\n"})
	register(t, "test-stream4", srv.URL, OpenAIChat, authBearer)

	if _, err := Stream(context.Background(), client(), Request{
		Provider: "test-stream4", Model: "m",
		Messages: []Message{{Role: "user", Text: "x"}},
	}, nil); err == nil {
		t.Fatal("没有文本却被当成成功")
	}
}

// 没实现流式的形状退回整段拿，TTFT 保持 0（未测），而不是编一个数。
func TestStreamFallsBackForOtherWires(t *testing.T) {
	srv, _ := fake(t, `{"model":"claude-x","content":[{"type":"text","text":"好"}],"usage":{"input_tokens":3,"output_tokens":1}}`)
	register(t, "test-anth-nostream", srv.URL, Anthropic, authAnthropic)

	resp, err := Stream(context.Background(), client(), Request{
		Provider: "test-anth-nostream", Model: "claude-x",
		Messages: []Message{{Role: "user", Text: "x"}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "好" {
		t.Fatalf("文本 = %q", resp.Text)
	}
	if resp.TTFT != 0 {
		t.Fatalf("没实现流式的形状不该有 TTFT，得到 %v", resp.TTFT)
	}
}
