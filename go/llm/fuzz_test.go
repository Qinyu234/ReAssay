package llm_test

import (
	"bytes"
	"io"
	"net/http"
	"testing"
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

	f.Add([]byte("{\"model\":\"m\",\"choices\":[{\"message\":{\"content\":\"hi\"},\"finish_" +
		"reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":3,\"completion_toke" + "ns\":2}}"))
	f.Add([]byte(``))
	f.Add([]byte(`{"choices":[]}`))
	f.Add([]byte("{\"choices\":[{\"message\":{\"content\":\"\\u0000\",\"tool_calls\":[{\"i" +
		"d\":1}]}}],\"usage\":{\"prompt_tokens\":-99999999999999999999}}"))
	f.Add([]byte(`{"content":[{"type":"text","text":"anthropic ok"}],"model":"m"}`))
	f.Add([]byte("{\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"gemini ok\"}]}}]" + ",\"modelVersion\":\"m\"}"))

	providers := []string{"openai", "anthropic", "gemini"}

	f.Fuzz(func(t *testing.T, raw []byte) {
		(&reassayLit7ab8db4fCapture{v0: maxInput, v1: maxErrText, v2: providers}).reassayLit7ab8db4f(t, raw)
	},
	)
}
