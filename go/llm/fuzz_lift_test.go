package llm_test

import (
	"bytes"
	"context"

	"net/http"
	"testing"

	"reassay/llm"
)

type reassayLit7ab8db4fCapture struct {
	v0 untyped
	v1 untyped
	v2 []string
}

func (__liftctx *reassayLit7ab8db4fCapture) reassayLit7ab8db4f(t *testing.T, raw []byte) {
	if len(raw) > __liftctx.v0 {
		t.Skip()
	}
	client := &llm.Client{
		HTTP: &http.Client{Transport: fixedResponseTransport{body: raw}},
		Key:  func(string) (string, error) { return "fuzz-key", nil },
	}
	for _, provider := range __liftctx.v2 {
		resp, err := llm.Call(context.Background(), client, llm.Request{
			Provider: provider,
			Model:    "fuzz-model",
			Messages: []llm.Message{{Role: "user", Text: "hi"}},
		})
		if err != nil {
			if len(err.Error()) > __liftctx.v1 {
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
}
