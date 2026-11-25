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
		Messages: []Message{{Role: "user", Text: "are you there"}},
	}, onDelta)
}

func TestStreamOpenAIChat(t *testing.T) {
	srv, c := sse(t, []string{
		`data: {"model":"deepseek-flash","choices":[{"delta":{"role":"assistant"}}]}` + "\n\n",
		`data: {"model":"deepseek-flash","choices":[{"delta":{"content":"hel"}}]}` + "\n\n",
		`data: {"model":"deepseek-flash","choices":[{"delta":{"content":"lo"}}]}` + "\n\n",
		`data: {"choices":[],"usage":{"prompt_tokens":100,"completion_tokens":2,"completion_tokens_details":{"reasoning_tokens":1},"prompt_tokens_details":{"cached_tokens":64}}}` + "\n\n",
		"data: [DONE]\n\n",
	})
	register(t, "t-oai", srv.URL, OpenAIChat, authBearer)

	var got strings.Builder
	resp, err := streamInto(t, "t-oai", func(d string) { got.WriteString(d) })
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != "hello" || resp.Text != "hello" {
		t.Fatalf("concatenation is wrong: %q / %q", got.String(), resp.Text)
	}
	if resp.TTFT <= 0 {
		t.Fatal("TTFT was not measured")
	}
	if resp.Usage.Input != 36 || resp.Usage.CacheRead != 64 || resp.Usage.Output != 2 {
		t.Fatalf("usage is not aligned: %+v", resp.Usage)
	}
	if resp.Usage.Reasoning != 1 {
		t.Fatalf("streaming reasoning tokens were not parsed: %+v", resp.Usage)
	}

	body := decodeBody(t, c.body)
	if body["stream"] != true {
		t.Fatal("streaming was not requested")
	}
	opts, _ := body["stream_options"].(map[string]any)
	if opts["include_usage"] != true {
		t.Fatal("include_usage was not requested")
	}
	if got := c.header.Get("Accept"); got != "text/event-stream" {
		t.Fatalf("Accept = %q", got)
	}
}

func TestStreamAnthropic(t *testing.T) {
	srv, c := sse(t, []string{
		"event: message_start\n" + `data: {"type":"message_start","message":{"model":"claude-x","usage":{"input_tokens":12,"cache_read_input_tokens":900}}}` + "\n\n",
		"event: content_block_start\n" + `data: {"type":"content_block_start","index":0}` + "\n\n",
		"event: content_block_delta\n" + `data: {"type":"content_block_delta","delta":{"type":"text_delta","text":"O"}}` + "\n\n",
		"event: content_block_delta\n" + `data: {"type":"content_block_delta","delta":{"type":"text_delta","text":"K"}}` + "\n\n",
		"event: message_delta\n" + `data: {"type":"message_delta","usage":{"output_tokens":3}}` + "\n\n",
		"event: message_stop\n" + `data: {"type":"message_stop"}` + "\n\n",
	})
	register(t, "t-ant", srv.URL, Anthropic, authAnthropic)

	resp, err := streamInto(t, "t-ant", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "OK" {
		t.Fatalf("text = %q", resp.Text)
	}
	if resp.Model != "claude-x" {
		t.Fatalf("model = %q", resp.Model)
	}
	if resp.Usage.Input != 12 || resp.Usage.CacheRead != 900 || resp.Usage.Output != 3 {
		t.Fatalf("usage is not aligned: %+v", resp.Usage)
	}

	body := decodeBody(t, c.body)
	if body["stream"] != true {
		t.Fatal("streaming was not requested")
	}
	if c.header.Get("anthropic-version") == "" {
		t.Fatal("missing anthropic-version")
	}
}

func TestAnthropicDeltaWithoutInputKeepsIt(t *testing.T) {
	srv, _ := sse(t, []string{
		"event: message_start\n" + `data: {"type":"message_start","message":{"usage":{"input_tokens":12,"cache_read_input_tokens":900}}}` + "\n\n",
		"event: content_block_delta\n" + `data: {"type":"content_block_delta","delta":{"type":"text_delta","text":"O"}}` + "\n\n",
		"event: message_delta\n" + `data: {"type":"message_delta","usage":{"output_tokens":3}}` + "\n\n",
	})
	register(t, "t-ant2", srv.URL, Anthropic, authAnthropic)

	resp, err := streamInto(t, "t-ant2", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Usage.Input != 12 {
		t.Fatalf("input tokens were zeroed: %+v", resp.Usage)
	}
}

func TestStreamGemini(t *testing.T) {
	srv, c := sse(t, []string{
		`data: {"modelVersion":"gemini-x","candidates":[{"content":{"parts":[{"text":"thinking","thought":true}]}}]}` + "\n\n",
		`data: {"modelVersion":"gemini-x","candidates":[{"content":{"parts":[{"text":"here"}]}}]}` + "\n\n",
		`data: {"candidates":[{"content":{"parts":[{"text":"!"}]}}],"usageMetadata":{"promptTokenCount":100,"candidatesTokenCount":5,"thoughtsTokenCount":40,"cachedContentTokenCount":64}}` + "\n\n",
	})
	register(t, "t-gem", srv.URL, Gemini, authGoogle)

	resp, err := streamInto(t, "t-gem", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "here!" {
		t.Fatalf("text = %q", resp.Text)
	}
	if !strings.Contains(c.path, ":streamGenerateContent") {
		t.Fatalf("path = %q", c.path)
	}
	if c.query != "alt=sse" {
		t.Fatalf("query = %q", c.query)
	}
	if resp.Usage.Output != 45 {
		t.Fatalf("output should include reasoning: %+v", resp.Usage)
	}
	if resp.Usage.Reasoning != 40 {
		t.Fatalf("reasoning tokens are not reported separately: %+v", resp.Usage)
	}
	if resp.Usage.Input != 36 || resp.Usage.CacheRead != 64 {
		t.Fatalf("input is not aligned: %+v", resp.Usage)
	}
}

func TestStreamOpenAIResponses(t *testing.T) {
	srv, c := sse(t, []string{
		"event: response.created\n" + `data: {"type":"response.created"}` + "\n\n",
		"event: response.output_text.delta\n" + `data: {"type":"response.output_text.delta","delta":"an"}` + "\n\n",
		"event: response.output_text.delta\n" + `data: {"type":"response.output_text.delta","delta":"swer"}` + "\n\n",
		"event: response.completed\n" + `data: {"type":"response.completed","response":{"model":"gpt-x","usage":{"input_tokens":50,"output_tokens":2,"input_tokens_details":{"cached_tokens":32},"output_tokens_details":{"reasoning_tokens":1}}}}` + "\n\n",
	})
	register(t, "t-resp", srv.URL, OpenAIResponses, authBearer)

	resp, err := streamInto(t, "t-resp", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "answer" {
		t.Fatalf("text = %q", resp.Text)
	}
	if resp.Usage.Input != 18 || resp.Usage.CacheRead != 32 || resp.Usage.Output != 2 {
		t.Fatalf("usage is not aligned: %+v", resp.Usage)
	}
	if resp.Usage.Reasoning != 1 {
		t.Fatalf("streaming Responses reasoning tokens were not parsed: %+v", resp.Usage)
	}

	body := decodeBody(t, c.body)
	if body["stream"] != true {
		t.Fatal("streaming was not requested")
	}
}

func TestStreamErrorFrame(t *testing.T) {
	srv, _ := sse(t, []string{`data: {"error":{"message":"rate limited"}}` + "\n\n"})
	register(t, "t-err", srv.URL, OpenAIChat, authBearer)

	_, err := streamInto(t, "t-err", nil)
	if err == nil || !strings.Contains(err.Error(), "rate limited") {
		t.Fatalf("error frame was swallowed: %v", err)
	}
}

func TestStreamWithoutTextIsAnError(t *testing.T) {
	srv, _ := sse(t, []string{"data: [DONE]\n\n"})
	register(t, "t-empty", srv.URL, OpenAIChat, authBearer)

	if _, err := streamInto(t, "t-empty", nil); err == nil {
		t.Fatal("no text was produced, yet it was treated as success")
	}
}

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
		t.Fatalf("expected 2 frames, got %d: %+v", len(got), got)
	}
	if got[0].Event != "ping" || got[0].Data != `{"a":1}` {
		t.Fatalf("first frame is wrong: %+v", got[0])
	}
	if got[1].Data != "line1\nline2" {
		t.Fatalf("multiline data concatenation is wrong: %q", got[1].Data)
	}
}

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
		t.Fatalf("got %+v", got)
	}
}
