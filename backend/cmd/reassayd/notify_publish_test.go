package main

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/reassay/reassay/internal/gateway"
)

func TestAppendPublishesContextEventAppended(t *testing.T) {
	sb := openTestBackend(t)
	ctx := context.Background()
	if err := seedSessionWorld(ctx, sb); err != nil {
		t.Fatal(err)
	}
	hub := gateway.NewHub(func() time.Time { return time.UnixMilli(1_700_000_000_000) })
	sb.SetHub(hub)

	res, err := sb.Append(ctx, gateway.AppendParams{
		ContextID:      "ctx-s",
		Role:           "user",
		Text:           "publish me",
		PrincipalToken: "ptok",
	})
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
	if res.Seq < 1 {
		t.Fatalf("seq = %d", res.Seq)
	}

	got := hub.Snapshot()
	if !hubHasName(got, gateway.NotifyContextAppended) {
		t.Fatalf("after Append, hub has no %s; got %v", gateway.NotifyContextAppended, hubNames(got))
	}
	note := firstNamed(got, gateway.NotifyContextAppended)
	var payload map[string]any
	if err := json.Unmarshal(note.Data, &payload); err != nil {
		t.Fatalf("payload: %v", err)
	}
	if payload["context_id"] != "ctx-s" {
		t.Fatalf("context_id = %v", payload["context_id"])
	}
	if int64(payload["seq"].(float64)) != res.Seq {
		t.Fatalf("seq payload = %v want %d", payload["seq"], res.Seq)
	}
}

func TestDecidePublishesSessionChanged(t *testing.T) {
	sb := openTestBackend(t)
	ctx := context.Background()
	if err := seedSessionWorld(ctx, sb); err != nil {
		t.Fatal(err)
	}
	tok := make([]byte, 32)
	argsHash := make([]byte, 32)
	tok[0], argsHash[0] = 1, 2
	if _, err := sb.sql.Exec(ctx, `
INSERT INTO turn_tokens (token_sha256, principal_id, session_id, grant_id, turn_id, expires_at_ms, revoked)
VALUES (?, ?, ?, ?, ?, ?, 0)`,
		tok, "principal-s", "sess-s", "grant-s", "turn-s", time.Now().UnixMilli()+60_000,
	); err != nil {
		t.Fatalf("seed turn_token: %v", err)
	}
	if _, err := sb.sql.Exec(ctx, `
INSERT INTO exec_tickets (ticket_id, token_sha256, grant_id, turn_id, op, args_sha256, expires_at_ms, consumed)
VALUES (?, ?, ?, ?, ?, ?, ?, 0)`,
		"t-pub", tok, "grant-s", "turn-s", "fs_cat", argsHash, time.Now().UnixMilli()+60_000,
	); err != nil {
		t.Fatalf("seed ticket: %v", err)
	}
	hub := gateway.NewHub(time.Now)
	sb.SetHub(hub)

	_, err := sb.Decide(ctx, gateway.DecideParams{TicketID: "t-pub", Decision: "allow_once"})
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	got := hub.Snapshot()
	if !hubHasName(got, gateway.NotifySessionChanged) && !hubHasName(got, gateway.NotifyWaitStateChanged) {
		t.Fatalf("after Decide, want session.changed or wait_state.changed; got %v", hubNames(got))
	}
}

func TestForkPublishesSnapshotCommitted(t *testing.T) {
	sb := openTestBackend(t)
	ctx := context.Background()
	if err := seedSessionWorld(ctx, sb); err != nil {
		t.Fatal(err)
	}
	hub := gateway.NewHub(time.Now)
	sb.SetHub(hub)

	_, err := sb.Fork(ctx, gateway.ForkParams{
		SnapID:          "snap-s",
		TargetMountPath: "wp-s/@fork-test",
		PrincipalToken:  "ptok",
	})
	if err != nil {
		t.Fatalf("Fork: %v", err)
	}
	got := hub.Snapshot()
	if !hubHasName(got, gateway.NotifySnapshotCommitted) {
		t.Fatalf("after Fork, hub has no %s; got %v", gateway.NotifySnapshotCommitted, hubNames(got))
	}
}

func hubHasName(notes []gateway.Notification, name string) bool {
	for _, n := range notes {
		if n.Name == name {
			return true
		}
	}
	return false
}

func firstNamed(notes []gateway.Notification, name string) gateway.Notification {
	for _, n := range notes {
		if n.Name == name {
			return n
		}
	}
	return gateway.Notification{}
}

func hubNames(notes []gateway.Notification) []string {
	out := make([]string, 0, len(notes))
	for _, n := range notes {
		out = append(out, n.Name)
	}
	return out
}
