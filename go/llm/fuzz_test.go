package llm_test

// FuzzWireDecode 用假的 http.RoundTripper 把任意字节当作响应体交给
// llm.Call；Call 负责按 provider 选 wire 并解码。没有网络、没有 sleep。
//
// 断言：解码（含错误路径）不 panic；错误信息长度有界；成功时 Raw 原样
// 保留输入。OpenAI Responses 没有对应的导出 Vendor 入口，不在本目标覆盖内。

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"

	"reassay/llm"
)

type fixedResponseTransport struct {
	body []byte
}

func (tr fixedResponseTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Header:     make(http.Header),
		Body:       io.NopCloser(bytes.NewReader(tr.body)),
		Request:    req,
	}, nil
}

func FuzzWireDecode(f *testing.F) {
	const (
		maxInput   = 256 << 10
		maxErrText = 4 << 10
	)

	f.Add([]byte(`{"model":"m","choices":[{"message":{"content":"hi"},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":2}}`))
	f.Add([]byte(``))
	f.Add([]byte(`{"choices":[]}`))
	f.Add([]byte(`{"choices":[{"message":{"content":"\u0000","tool_calls":[{"id":1}]}}],"usage":{"prompt_tokens":-99999999999999999999}}`))
	f.Add([]byte(`{"content":[{"type":"text","text":"anthropic ok"}],"model":"m"}`))
	f.Add([]byte(`{"candidates":[{"content":{"parts":[{"text":"gemini ok"}]}}],"modelVersion":"m"}`))

	providers := []string{"openai", "anthropic", "gemini"}

	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > maxInput {
			t.Skip()
		}
		client := &llm.Client{
			HTTP: &http.Client{Transport: fixedResponseTransport{body: raw}},
			Key:  func(string) (string, error) { return "fuzz-key", nil },
		}
		for _, provider := range providers {
			resp, err := llm.Call(context.Background(), client, llm.Request{
				Provider: provider,
				Model:    "fuzz-model",
				Messages: []llm.Message{{Role: "user", Text: "hi"}},
			})
			if err != nil {
				if len(err.Error()) > maxErrText {
					t.Fatalf("%s: error text grew to %d bytes for %d bytes of response", provider, len(err.Error()), len(raw))
				}
				continue
			}
			if resp == nil {
				t.Fatalf("%s: nil response without error", provider)
			}
			if !bytes.Equal(resp.Raw, raw) {
				t.Fatalf("%s: response Raw changed: got %d bytes, want %d", provider, len(resp.Raw), len(raw))
			}
		}
	})
}
