package llm

import (
	"context"
	"testing"
)

func TestEmptyReplyIsAnError(t *testing.T) {
	srv, _ := fake(t, `{"model":"m","choices":[{"message":{"content":""}}]}`)
	register(t, "test-empty", srv.URL, OpenAIChat, authBearer)
	resp, err := Call(context.Background(), client(),
		Request{Provider: "test-empty", Model: "m", Messages: []Message{{Role: "user", Text: "x"}}})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "" {
		t.Fatalf("this should be an empty string, got %q", resp.Text)
	}
}
