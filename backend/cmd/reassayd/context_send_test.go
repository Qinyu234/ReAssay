package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/reassay/reassay/internal/gateway"
)

func TestContextSendOllamaReservationIdempotencyAndAppendOnly(t *testing.T) {
	var calls atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/api/chat" {
			t.Errorf("path=%s", r.URL.Path)
		}
		var request map[string]any
		_ = json.NewDecoder(r.Body).Decode(&request)
		if request["model"] != "qwen3.5:4b" {
			t.Errorf("model=%v", request["model"])
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"model":"qwen3.5:4b","done":true,"message":{"role":"assistant","content":"ollama ok"}}`)
	}))
	defer server.Close()

	sb := openTestBackend(t)
	ctx := context.Background()
	if err := seedSessionWorld(ctx, sb); err != nil {
		t.Fatal(err)
	}
	_, err := sb.sql.Exec(ctx, `INSERT INTO meta_endpoints (endpoint_id, wire_protocol, base_url, data_tier, enabled) VALUES ('ollama-local', 'custom_adapter', ?, 'local_only', 1)`, server.URL)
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
	model := `{"provider":"ollama","endpoint_id":"ollama-local","model_id":"qwen3.5:4b"}`
	_, err = sb.sql.Exec(ctx, `UPDATE sessions SET model_spec_json = ? WHERE session_id = 'sess-s'`, model)
	if err != nil {
		t.Fatal(err)
	}
	appended, err := sb.Append(ctx, gateway.AppendParams{ContextID: "ctx-s", Role: "user", Text: "Say hello", PrincipalToken: "test-token"})
	if err != nil || appended.Seq != 1 {
		t.Fatalf("append=%+v err=%v", appended, err)
	}

	expected := int64(1)
	params := gateway.SendParams{ContextID: "ctx-s", ExpectedSeq: &expected, IdempotencyKey: "send-1", ModelSpec: json.RawMessage(model), PrincipalToken: "test-token"}
	result, err := sb.Send(ctx, params)
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if result.Status != "COMMITTED" || result.ReservationID == "" {
		t.Fatalf("result=%+v", result)
	}
	if calls.Load() != 1 {
		t.Fatalf("provider calls=%d", calls.Load())
	}

	retry, err := sb.Send(ctx, params)
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if retry != result {
		t.Fatalf("retry=%+v want=%+v", retry, result)
	}
	if calls.Load() != 1 {
		t.Fatalf("duplicate provider call=%d", calls.Load())
	}

	read, err := sb.Read(ctx, gateway.ReadParams{ContextID: "ctx-s", Limit: intPtr(10)})
	if err != nil {
		t.Fatal(err)
	}
	if read.BoundarySeq != 2 || len(read.Items) != 2 {
		t.Fatalf("read=%+v", read)
	}
	assistant := read.Items[1]
	if assistant.Role != "assistant" || len(assistant.Blocks) != 1 || assistant.Blocks[0].Text != "ollama ok" {
		t.Fatalf("assistant=%+v", assistant)
	}
	var reservations int
	if err := sb.sql.QueryRow(ctx, `SELECT COUNT(*) FROM context_send_reservations WHERE status = 'COMMITTED'`).Scan(&reservations); err != nil {
		t.Fatal(err)
	}
	if reservations != 1 {
		t.Fatalf("reservations=%d", reservations)
	}

	mismatch := params
	mismatch.IdempotencyKey = params.IdempotencyKey
	mismatch.ModelSpec = json.RawMessage(`{"provider":"ollama","endpoint_id":"ollama-local","model_id":"different"}`)
	if _, err := sb.Send(ctx, mismatch); gateway.ErrCodeOf(err) != gateway.ErrIdempotencyPayloadMismatch {
		t.Fatalf("mismatch err=%v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("provider called after mismatch=%d", calls.Load())
	}
}

func TestContextSendRejectsUnauthorizedEndpointBeforeEgress(t *testing.T) {
	sb := openTestBackend(t)
	ctx := context.Background()
	if err := seedSessionWorld(ctx, sb); err != nil {
		t.Fatal(err)
	}
	_, err := sb.sql.Exec(ctx, `INSERT INTO meta_endpoints (endpoint_id, wire_protocol, base_url, data_tier, enabled) VALUES ('ollama-local', 'custom_adapter', 'http://127.0.0.1:11434', 'local_only', 1)`)
	if err != nil {
		t.Fatal(err)
	}
	model := `{"provider":"ollama","endpoint_id":"ollama-local","model_id":"qwen3.5:4b"}`
	_, err = sb.sql.Exec(ctx, `UPDATE sessions SET model_spec_json = ? WHERE session_id = 'sess-s'`, model)
	if err != nil {
		t.Fatal(err)
	}
	_, err = sb.Append(ctx, gateway.AppendParams{ContextID: "ctx-s", Role: "user", Text: "hello", PrincipalToken: "test-token"})
	if err != nil {
		t.Fatal(err)
	}
	expected := int64(1)
	_, err = sb.Send(ctx, gateway.SendParams{ContextID: "ctx-s", ExpectedSeq: &expected, IdempotencyKey: "no-grant", ModelSpec: json.RawMessage(model), PrincipalToken: "test-token"})
	if gateway.ErrCodeOf(err) != gateway.ErrUnauthorizedScope {
		t.Fatalf("err=%v", err)
	}
}
