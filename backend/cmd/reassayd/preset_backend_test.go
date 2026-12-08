package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/reassay/reassay/internal/cas"
	"github.com/reassay/reassay/internal/gateway"
)

func seedPresetWorld(t *testing.T, sb *storeBackend, hostDir string) string {
	t.Helper()
	ctx := context.Background()
	readme, err := sb.blobs.Put([]byte("alpha\nbeta\n"))
	if err != nil {
		t.Fatal(err)
	}
	mainGo, err := sb.blobs.Put([]byte("package main\n"))
	if err != nil {
		t.Fatal(err)
	}
	srcTree := cas.NewTree(cas.Entry{Name: "main.go", Kind: cas.KindFile, Hash: mainGo})
	srcRaw, err := srcTree.EntriesJSON()
	if err != nil {
		t.Fatal(err)
	}
	srcHash := srcTree.Hash()
	if _, err := sb.sql.Exec(ctx, `INSERT INTO file_trees (tree_sha256, entries_json) VALUES (?, ?)`, srcHash[:], string(srcRaw)); err != nil {
		t.Fatal(err)
	}
	rootTree := cas.NewTree(
		cas.Entry{Name: "README.md", Kind: cas.KindFile, Hash: readme},
		cas.Entry{Name: "src", Kind: cas.KindDir, Hash: srcHash},
	)
	rootRaw, err := rootTree.EntriesJSON()
	if err != nil {
		t.Fatal(err)
	}
	rootHash := rootTree.Hash()
	if _, err := sb.sql.Exec(ctx, `INSERT INTO file_trees (tree_sha256, entries_json) VALUES (?, ?)`, rootHash[:], string(rootRaw)); err != nil {
		t.Fatal(err)
	}

	stmts := []struct {
		q string
		a []any
	}{
		{`INSERT INTO meta_workspaces (wp_id, name, boxfile_toml, created_hlc_wall_ms, created_hlc_counter)
		  VALUES (?, ?, ?, ?, ?)`, []any{"wp-p", "wp-p", "{}", int64(1), int64(0)}},
		{`INSERT INTO meta_workspace_roots (wp_id, mount_path, host_path, mount_mode)
		  VALUES (?, ?, ?, 'live')`, []any{"wp-p", "workspace", hostDir}},
		{`INSERT INTO meta_presets (preset_id, name, system_prompt, tool_defs_json, edit_lowering_adapter, created_at_ms)
		  VALUES (?, ?, ?, ?, ?, ?)`, []any{"preset-p", "preset-p", "", "[]", "verbatim_replace", int64(1)}},
		{`INSERT INTO context_streams (context_id, preset_id, current_seq, lease_epoch)
		  VALUES (?, ?, ?, ?)`, []any{"ctx-p", "preset-p", int64(0), 0}},
		{`INSERT INTO snapshots (snap_id, wp_id, parent_snap_id, root_tree_sha256, hlc_wall_ms, hlc_counter)
		  VALUES (?, ?, NULL, ?, ?, ?)`, []any{"snap-p", "wp-p", rootHash[:], int64(1), int64(0)}},
		{`INSERT INTO branches (branch_id, wp_id, parent_branch_id, fork_snap_id, head_snap_id, version_seq)
		  VALUES (?, ?, NULL, ?, ?, ?)`, []any{"main", "wp-p", "snap-p", "snap-p", int64(0)}},
		{`INSERT INTO session_grants (grant_id, allowed_ops_json, wp_scopes_json, max_depth)
		  VALUES (?, ?, ?, ?)`, []any{"grant-p", `["*"]`, `{"wp-p":{"mode":"RW","path_prefixes":[]}}`, 1}},
		{`INSERT INTO sessions (session_id, wp_id, active_context_id, branch_id, grant_id, wait_state, model_spec_json, active_turn_id)
		  VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, []any{"sess-p", "wp-p", "ctx-p", "main", "grant-p", "Ready", "{}", "turn-p"}},
	}
	for _, s := range stmts {
		if _, err := sb.sql.Exec(ctx, s.q, s.a...); err != nil {
			t.Fatal(err)
		}
	}
	tokenHash := sha256.Sum256([]byte("preset-token"))
	if _, err := sb.sql.Exec(ctx, `
INSERT INTO turn_tokens (token_sha256, principal_id, session_id, grant_id, turn_id, expires_at_ms, revoked)
VALUES (?, ?, ?, ?, ?, ?, 0)`,
		tokenHash[:], "principal-p", "sess-p", "grant-p", "turn-p", time.Now().Add(5*time.Minute).UnixMilli(),
	); err != nil {
		t.Fatal(err)
	}
	return rootHash.String()
}

func callPreset(t *testing.T, sb *storeBackend, name, args string) gateway.PresetResult {
	t.Helper()
	out, err := sb.Preset(context.Background(), gateway.PresetParams{
		PrincipalToken: "preset-token",
		SessionID:      "sess-p",
		Op:             "tools/call",
		Name:           name,
		Arguments:      json.RawMessage(args),
	})
	if err != nil {
		t.Fatalf("Preset(%s): %v detail=%+v", name, err, gateway.AsError(err).Detail)
	}
	return out
}

func TestPresetCallsAllSixTools(t *testing.T) {
	sb := openTestBackend(t)
	host := t.TempDir()
	seedPresetWorld(t, sb, host)

	calls := []struct {
		name string
		args string
	}{
		{"Read", `{"path":"workspace/README.md"}`},
		{"Grep", `{"pattern":"alpha","path_prefix":"workspace"}`},
		{"Glob", `{"dir_path":"workspace","pattern":"*.md"}`},
		{"Command", `{"command":"fs_ls workspace"}`},
		{"Edit", `{"path":"workspace/README.md","old_string":"beta","new_string":"gamma"}`},
		{"Write", `{"path":"workspace/created.txt","content":"created\n"}`},
	}
	for _, call := range calls {
		out := callPreset(t, sb, call.name, call.args)
		if out.Output == nil {
			t.Fatalf("%s returned nil output", call.name)
		}
	}

	var head string
	if err := sb.sql.QueryRow(context.Background(),
		`SELECT head_snap_id FROM branches WHERE wp_id = 'wp-p' AND branch_id = 'main'`).Scan(&head); err != nil {
		t.Fatal(err)
	}
	if head == "snap-p" {
		t.Fatal("branch head did not advance after Edit/Write")
	}
	for name, want := range map[string]string{"README.md": "alpha\ngamma\n", "created.txt": "created\n"} {
		got, err := os.ReadFile(filepath.Join(host, name))
		if err != nil {
			t.Fatalf("live %s: %v", name, err)
		}
		if string(got) != want {
			t.Fatalf("live %s = %q, want %q", name, got, want)
		}
	}
}

func TestPresetAuthorityFailClosed(t *testing.T) {
	sb := openTestBackend(t)
	seedPresetWorld(t, sb, t.TempDir())
	ctx := context.Background()

	cases := []struct {
		name   string
		params gateway.PresetParams
		code   string
	}{
		{
			name:   "empty token",
			params: gateway.PresetParams{SessionID: "sess-p", Op: "tools/call", Name: "Read", Arguments: json.RawMessage(`{"path":"workspace/README.md"}`)},
			code:   gateway.ErrUnauthenticated,
		},
		{
			name:   "unsupported op",
			params: gateway.PresetParams{PrincipalToken: "preset-token", SessionID: "sess-p", Op: "call", Name: "Read", Arguments: json.RawMessage(`{"path":"workspace/README.md"}`)},
			code:   gateway.ErrInvalidParams,
		},
		{
			name:   "unknown session",
			params: gateway.PresetParams{PrincipalToken: "preset-token", SessionID: "missing", Op: "tools/call", Name: "Read", Arguments: json.RawMessage(`{"path":"workspace/README.md"}`)},
			code:   gateway.ErrUnknownSession,
		},
		{
			name:   "bad turn token",
			params: gateway.PresetParams{PrincipalToken: "wrong", SessionID: "sess-p", Op: "tools/call", Name: "Read", Arguments: json.RawMessage(`{"path":"workspace/README.md"}`)},
			code:   gateway.ErrTurnRevoked,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := sb.Preset(ctx, tc.params)
			if got := gateway.ErrCodeOf(err); got != tc.code {
				t.Fatalf("code = %q, want %q", got, tc.code)
			}
		})
	}

	var rootTree []byte
	if err := sb.sql.QueryRow(ctx, `SELECT root_tree_sha256 FROM snapshots WHERE snap_id = 'snap-p'`).Scan(&rootTree); err != nil {
		t.Fatal(err)
	}
	if _, err := sb.sql.Exec(ctx, `INSERT INTO snapshots (snap_id, wp_id, parent_snap_id, root_tree_sha256, hlc_wall_ms, hlc_counter)
		VALUES (?, ?, NULL, ?, ?, ?)`, "snap-orphan", "wp-p", rootTree, int64(2), int64(0)); err != nil {
		t.Fatal(err)
	}
	_, err := sb.Preset(ctx, gateway.PresetParams{
		PrincipalToken: "preset-token", SessionID: "sess-p", BaseSnapID: "snap-orphan", Op: "tools/call",
		Name: "Read", Arguments: json.RawMessage(`{"path":"workspace/README.md"}`),
	})
	if got := gateway.ErrCodeOf(err); got != gateway.ErrUnauthorizedScope {
		t.Fatalf("unreachable base code = %q, want %q", got, gateway.ErrUnauthorizedScope)
	}

	if _, err := sb.sql.Exec(ctx, `UPDATE turn_tokens SET revoked = 1`); err != nil {
		t.Fatal(err)
	}
	_, err = sb.Preset(ctx, gateway.PresetParams{
		PrincipalToken: "preset-token", SessionID: "sess-p", Op: "tools/call",
		Name: "Read", Arguments: json.RawMessage(`{"path":"workspace/README.md"}`),
	})
	if got := gateway.ErrCodeOf(err); got != gateway.ErrTurnRevoked {
		t.Fatalf("revoked token code = %q, want %q", got, gateway.ErrTurnRevoked)
	}
}

func TestPresetRejectsEditAnchorMismatch(t *testing.T) {
	sb := openTestBackend(t)
	seedPresetWorld(t, sb, t.TempDir())
	_, err := sb.Preset(context.Background(), gateway.PresetParams{
		PrincipalToken: "preset-token", SessionID: "sess-p", Op: "tools/call",
		Name: "Edit", Arguments: json.RawMessage(`{"path":"workspace/README.md","old_string":"missing","new_string":"x"}`),
	})
	if got := gateway.ErrCodeOf(err); got != gateway.ErrEditAnchorMismatch {
		t.Fatalf("code = %q, want %q", got, gateway.ErrEditAnchorMismatch)
	}
}
