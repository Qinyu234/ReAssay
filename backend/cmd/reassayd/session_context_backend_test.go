package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/reassay/reassay/internal/gateway"
)

func openTestBackend(t *testing.T) *storeBackend {
	t.Helper()
	dir := t.TempDir()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	b, closeFn, err := openStoreBackend(context.Background(), dir, devSeedConfig{}, log)
	if err != nil {
		t.Fatalf("openStoreBackend: %v", err)
	}
	t.Cleanup(func() { _ = closeFn() })
	return b.(*storeBackend)
}

func seedSessionWorld(ctx context.Context, sb *storeBackend) error {
	stmts := []struct {
		q string
		a []any
	}{
		{`INSERT INTO meta_workspaces (wp_id, name, boxfile_toml, created_hlc_wall_ms, created_hlc_counter)
		  VALUES (?, ?, ?, ?, ?)`, []any{"wp-s", "wp-s", "{}", int64(1), int64(0)}},
		{`INSERT INTO meta_presets (preset_id, name, system_prompt, tool_defs_json, edit_lowering_adapter, created_at_ms)
		  VALUES (?, ?, ?, ?, ?, ?)`, []any{"preset-s", "preset-s", "", "[]", "verbatim_replace", int64(1)}},
		{`INSERT INTO context_streams (context_id, preset_id, current_seq, lease_epoch)
		  VALUES (?, ?, ?, ?)`, []any{"ctx-s", "preset-s", int64(0), 0}},
		{`INSERT INTO file_trees (tree_sha256, entries_json) VALUES (zeroblob(32), '{}')`, []any{}},
		{`INSERT INTO snapshots (snap_id, wp_id, parent_snap_id, root_tree_sha256, hlc_wall_ms, hlc_counter)
		  VALUES (?, ?, NULL, zeroblob(32), ?, ?)`, []any{"snap-s", "wp-s", int64(1), int64(0)}},
		{`INSERT INTO branches (branch_id, wp_id, parent_branch_id, fork_snap_id, head_snap_id, version_seq)
		  VALUES (?, ?, NULL, ?, ?, ?)`, []any{"main", "wp-s", "snap-s", "snap-s", int64(0)}},
		{`INSERT INTO session_grants (grant_id, allowed_ops_json, wp_scopes_json, max_depth)
		  VALUES (?, ?, ?, ?)`, []any{"grant-s", `["fs_cat"]`, `{"wp-s":{}}`, 1}},
		{`INSERT INTO sessions (session_id, wp_id, active_context_id, branch_id, grant_id, wait_state, model_spec_json, active_turn_id)
		  VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, []any{"sess-s", "wp-s", "ctx-s", "main", "grant-s", "Ready", "{}", "turn-s"}},
	}
	for _, s := range stmts {
		if _, err := sb.sql.Exec(ctx, s.q, s.a...); err != nil {
			return err
		}
	}
	return nil
}

func TestSessionListAndGet(t *testing.T) {
	sb := openTestBackend(t)
	ctx := context.Background()
	if err := seedSessionWorld(ctx, sb); err != nil {
		t.Fatal(err)
	}
	list, err := sb.ListSessions(ctx, gateway.ListSessionsParams{WPID: "wp-s", Limit: intPtr(10)})
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if len(list.Items) != 1 || list.Items[0].SessionID != "sess-s" {
		t.Fatalf("list = %+v", list)
	}
	got, err := sb.GetSession(ctx, gateway.GetSessionParams{SessionID: "sess-s"})
	if err != nil || got.ActiveContextID != "ctx-s" {
		t.Fatalf("GetSession = %+v err=%v", got, err)
	}
	grants, err := sb.GetGrants(ctx, gateway.GetGrantsParams{SessionID: "sess-s"})
	if err != nil || len(grants.Grants) != 1 {
		t.Fatalf("GetGrants = %+v err=%v", grants, err)
	}
}

func TestContextReadAppendGrep(t *testing.T) {
	sb := openTestBackend(t)
	ctx := context.Background()
	if err := seedSessionWorld(ctx, sb); err != nil {
		t.Fatal(err)
	}
	read, err := sb.Read(ctx, gateway.ReadParams{ContextID: "ctx-s", Limit: intPtr(10)})
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if read.BoundarySeq != 0 || len(read.Items) != 0 {
		t.Fatalf("empty read = %+v", read)
	}
	app, err := sb.Append(ctx, gateway.AppendParams{
		ContextID: "ctx-s", Role: "user", Text: "hello grep needle", PrincipalToken: "tok",
	})
	if err != nil || app.Seq != 1 {
		t.Fatalf("Append = %+v err=%v", app, err)
	}
	read, err = sb.Read(ctx, gateway.ReadParams{ContextID: "ctx-s", Limit: intPtr(10)})
	if err != nil || len(read.Items) != 1 || read.Items[0].Blocks[0].Text != "hello grep needle" {
		t.Fatalf("read after append = %+v err=%v", read, err)
	}
	grep, err := sb.Grep(ctx, gateway.GrepParams{ContextID: "ctx-s", Pattern: "needle"})
	if err != nil || len(grep.Matches) != 1 {
		t.Fatalf("grep = %+v err=%v", grep, err)
	}
	_, err = sb.Send(ctx, gateway.SendParams{ContextID: "ctx-s", IdempotencyKey: "k1", PrincipalToken: "tok"})
	if gateway.ErrCodeOf(err) != errProviderNotConfigured {
		t.Fatalf("Send code = %q want ErrProviderNotConfigured", gateway.ErrCodeOf(err))
	}
}

func TestMetaPresetsListUpsert(t *testing.T) {
	sb := openTestBackend(t)
	ctx := context.Background()
	raw, err := sb.MetaList(ctx, gateway.MetaListParams{Entity: "presets"})
	if err != nil {
		t.Fatal(err)
	}
	var empty struct {
		Items []any `json:"items"`
	}
	_ = json.Unmarshal(raw, &empty)
	_, err = sb.MetaUpsert(ctx, gateway.MetaUpsertParams{
		Entity: "presets",
		Body:   json.RawMessage(`{"preset_id":"p-test","name":"p-test","system_prompt":"hi"}`),
	})
	if err != nil {
		t.Fatalf("MetaUpsert preset: %v", err)
	}
	raw, err = sb.MetaList(ctx, gateway.MetaListParams{Entity: "presets"})
	if err != nil {
		t.Fatal(err)
	}
	var listed struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(raw, &listed); err != nil || len(listed.Items) != 1 {
		t.Fatalf("presets list = %s", raw)
	}
}

func TestApprovalListDecide(t *testing.T) {
	sb := openTestBackend(t)
	ctx := context.Background()
	if err := seedSessionWorld(ctx, sb); err != nil {
		t.Fatal(err)
	}
	hash, _ := hex.DecodeString("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	exp := time.Now().Add(5 * time.Minute).UnixMilli()
	if _, err := sb.sql.Exec(ctx, `
INSERT INTO turn_tokens (token_sha256, principal_id, session_id, grant_id, turn_id, expires_at_ms, revoked)
VALUES (?, ?, ?, ?, ?, ?, 0)`,
		hash, "principal", "sess-s", "grant-s", "turn-s", exp,
	); err != nil {
		t.Fatal(err)
	}
	if _, err := sb.sql.Exec(ctx, `
INSERT INTO exec_tickets (ticket_id, token_sha256, grant_id, turn_id, op, args_sha256, expires_at_ms, consumed)
VALUES (?, ?, ?, ?, ?, ?, ?, 0)`,
		"tkt-s", hash, "grant-s", "turn-s", "fs_sed", hash, exp,
	); err != nil {
		t.Fatal(err)
	}
	tickets, err := sb.ListTickets(ctx, gateway.ListTicketsParams{Status: "pending", Limit: intPtr(10)})
	if err != nil || len(tickets.Items) != 1 {
		t.Fatalf("ListTickets = %+v err=%v", tickets, err)
	}
	if tickets.Items[0].Tier != 1 {
		t.Fatalf("tier = %d", tickets.Items[0].Tier)
	}
	dec, err := sb.Decide(ctx, gateway.DecideParams{TicketID: "tkt-s", Decision: "deny"})
	if err != nil || dec.Status != "denied" {
		t.Fatalf("Decide = %+v err=%v", dec, err)
	}
}

func intPtr(n int) *int { return &n }
