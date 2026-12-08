package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	historypkg "github.com/reassay/reassay/internal/history"
)

func TestLoadStagedTurnPhase2Validate(t *testing.T) {
	ctx := context.Background()
	path, err := ResolveSchemaDoc("")
	if err != nil {
		t.Fatal(err)
	}
	s, err := OpenSQLiteFile(filepath.Join(t.TempDir(), "staged.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if err := Bootstrap(ctx, s, path); err != nil {
		t.Fatal(err)
	}
	if err := seedMinimalHistory(ctx, s.DB()); err != nil {
		t.Fatal(err)
	}
	if err := seedStagedTurn(ctx, s.DB(), "tx-conflict",
		`[{"kind":"ContentRead","os_path":"/a"}]`, time.Now().Add(time.Hour).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if err := seedStagedTurn(ctx, s.DB(), "tx-clean",
		`[{"kind":"ContentRead","os_path":"/z"}]`, time.Now().Add(time.Hour).UnixMilli()); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UnixMilli()
	conflictTurn, err := LoadStagedTurn(ctx, s, "tx-conflict", now)
	if err != nil {
		t.Fatal(err)
	}
	since, err := LoadWritesSince(ctx, s, WritesSinceFilter{
		WpID: conflictTurn.WpID, BranchID: conflictTurn.BranchID, BaseSnapID: conflictTurn.BaseSnapID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if valErr := historypkg.Validate(conflictTurn.Txn, since); valErr == nil {
		t.Fatal("expected OCC conflict on /a")
	}

	cleanTurn, err := LoadStagedTurn(ctx, s, "tx-clean", now)
	if err != nil {
		t.Fatal(err)
	}
	sinceClean, err := LoadWritesSince(ctx, s, WritesSinceFilter{
		WpID: cleanTurn.WpID, BranchID: cleanTurn.BranchID, BaseSnapID: "snap-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if valErr := historypkg.Validate(cleanTurn.Txn, sinceClean); valErr != nil {
		t.Fatalf("unexpected conflict: %v", valErr)
	}

	_, err = LoadStagedTurn(ctx, s, "tx-nope", now)
	if !errors.Is(err, ErrStagedReadMissing) {
		t.Fatalf("missing tx err = %v", err)
	}
	if err := seedStagedTurn(ctx, s.DB(), "tx-old",
		`[{"kind":"ContentRead","os_path":"/z"}]`, time.Now().Add(-time.Hour).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	_, err = LoadStagedTurn(ctx, s, "tx-old", now)
	if !errors.Is(err, ErrStagedReadMissing) {
		t.Fatalf("expired err = %v", err)
	}
}

func seedStagedTurn(ctx context.Context, db *sql.DB, txID, preds string, expiresMs int64) error {
	if err := seedSessionChain(ctx, db); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx, `
INSERT INTO staged_reads (tx_id, wp_id, principal_id, session_id, turn_id, branch_id,
                          base_snap_id, predicates_json, expires_at_ms)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		txID, "wp-test", "principal-1", "sess-1", "turn-1", "main", "snap-0", preds, expiresMs,
	)
	if err != nil {
		return fmt.Errorf("staged_reads: %w", err)
	}
	return nil
}

func seedSessionChain(ctx context.Context, db *sql.DB) error {
	stmts := []struct {
		q string
		a []any
	}{
		{
			`INSERT OR IGNORE INTO meta_presets (preset_id, name, system_prompt, tool_defs_json, edit_lowering_adapter, created_at_ms)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			[]any{"preset-1", "preset-1", "", "[]", "verbatim_replace", int64(1)},
		},
		{
			`INSERT OR IGNORE INTO context_streams (context_id, preset_id, current_seq, lease_epoch)
			 VALUES (?, ?, ?, ?)`,
			[]any{"ctx-1", "preset-1", 0, 0},
		},
		{
			`INSERT OR IGNORE INTO session_grants (grant_id, allowed_ops_json, wp_scopes_json, max_depth)
			 VALUES (?, ?, ?, ?)`,
			[]any{"grant-1", "[]", "{}", 1},
		},
		{
			`INSERT OR IGNORE INTO sessions (session_id, wp_id, active_context_id, branch_id, grant_id, wait_state, model_spec_json)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			[]any{"sess-1", "wp-test", "ctx-1", "main", "grant-1", "Ready", "{}"},
		},
	}
	for i, s := range stmts {
		if _, err := db.ExecContext(ctx, s.q, s.a...); err != nil {
			return fmt.Errorf("session chain stmt %d: %w", i+1, err)
		}
	}
	return nil
}
