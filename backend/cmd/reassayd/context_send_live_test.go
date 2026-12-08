package main

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/reassay/reassay/internal/gateway"
)

func TestLiveOllamaQwen35ContextSend(t *testing.T) {
	if os.Getenv("REASSAY_LIVE_OLLAMA") != "1" {
		t.Skip("set REASSAY_LIVE_OLLAMA=1 to exercise local Ollama")
	}
	baseURL := os.Getenv("REASSAY_OLLAMA_BASE_URL")
	if baseURL == "" {
		baseURL = "http://127.0.0.1:11434"
	}
	modelID := os.Getenv("REASSAY_OLLAMA_MODEL")
	if modelID == "" {
		modelID = "qwen3.5:4b"
	}

	sb := openTestBackend(t)
	ctx := context.Background()
	if err := seedSessionWorld(ctx, sb); err != nil {
		t.Fatal(err)
	}
	_, err := sb.sql.Exec(ctx, `INSERT INTO meta_endpoints (endpoint_id, wire_protocol, base_url, data_tier, enabled) VALUES ('ollama-local', 'custom_adapter', ?, 'local_only', 1)`, baseURL)
	if err != nil {
		t.Fatal(err)
	}
	_, err = sb.sql.Exec(ctx, `INSERT INTO session_grants (grant_id, allowed_ops_json, wp_scopes_json, net_domains_json, allowed_endpoints_json, allowed_apps_json, exempt_exec_json, secret_refs_json, max_depth) VALUES ('grant-ollama', '["context.send"]', '{"wp-s":{}}', '[]', '["ollama-local"]', '[]', '[]', '[]', 1)`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = sb.sql.Exec(ctx, `UPDATE sessions SET grant_id = 'grant-ollama' WHERE session_id = 'sess-s'`)
	if err != nil {
		t.Fatal(err)
	}
	model, err := json.Marshal(map[string]any{"provider": "ollama", "endpoint_id": "ollama-local", "model_id": modelID, "reasoning_config": map[string]any{"think": false}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = sb.sql.Exec(ctx, `UPDATE sessions SET model_spec_json = ? WHERE session_id = 'sess-s'`, string(model))
	if err != nil {
		t.Fatal(err)
	}
	_, err = sb.Append(ctx, gateway.AppendParams{ContextID: "ctx-s", Role: "user", Text: "Reply with exactly: ollama-ready", PrincipalToken: "live-test"})
	if err != nil {
		t.Fatal(err)
	}
	expected := int64(1)
	result, err := sb.Send(ctx, gateway.SendParams{ContextID: "ctx-s", ExpectedSeq: &expected, IdempotencyKey: "live-ollama-1", ModelSpec: model, PrincipalToken: "live-test"})
	if err != nil {
		t.Fatalf("live context.send: %v", err)
	}
	if result.Status != "COMMITTED" {
		t.Fatalf("result=%+v", result)
	}
	read, err := sb.Read(ctx, gateway.ReadParams{ContextID: "ctx-s", Limit: intPtr(10)})
	if err != nil {
		t.Fatal(err)
	}
	if read.BoundarySeq != 2 || len(read.Items) != 2 || read.Items[1].Role != "assistant" {
		t.Fatalf("read=%+v", read)
	}
}
