package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

// IrreversibleRecord appends an `is_reversible = 0` marker for an external
// effect without advancing the branch head or materializing a new snapshot.
type IrreversibleRecord struct {
	WpID            string
	BranchID        string
	BaseSnapID      string
	WriterPrincipal string
	InvocationIDs   []string
	Descriptor      map[string]any
	HlcWallMs       int64
	HlcCounter      int64
}

func RecordIrreversible(ctx context.Context, tx Tx, rec IrreversibleRecord) (int64, error) {
	switch {
	case rec.WpID == "", rec.BranchID == "", rec.BaseSnapID == "":
		return 0, fmt.Errorf("%w: wp_id, branch_id and base_snap_id are required", ErrCommit)
	case rec.WriterPrincipal == "":
		return 0, fmt.Errorf("%w: writer_principal is required", ErrCommit)
	case rec.HlcWallMs < 0:
		return 0, fmt.Errorf("%w: negative hlc_wall_ms", ErrCommit)
	}

	head, _, err := branchHead(ctx, tx, rec.WpID, rec.BranchID)
	if err != nil {
		return 0, err
	}
	if head != rec.BaseSnapID {
		return 0, fmt.Errorf("%w: head %q, base %q", ErrStaleBranchHead, head, rec.BaseSnapID)
	}

	inv := rec.InvocationIDs
	if inv == nil {
		inv = []string{}
	}
	invocationJSON, err := json.Marshal(inv)
	if err != nil {
		return 0, err
	}
	descriptor := rec.Descriptor
	if descriptor == nil {
		descriptor = map[string]any{"kind": "external_effect"}
	}
	descriptorJSON, err := json.Marshal(descriptor)
	if err != nil {
		return 0, err
	}

	const q = `INSERT INTO tx_log (wp_id, branch_id, base_snap_id, new_snap_id, writer_principal,
		invocation_ids_json, read_set_json, write_set_json, forward_ops_json, compensation_ops_json,
		descriptor_json, hlc_wall_ms, hlc_counter, is_reversible)
		VALUES (?, ?, ?, ?, ?, ?, '[]', '[]', '[]', '[]', ?, ?, ?, 0)`
	res, err := tx.Exec(ctx, q,
		rec.WpID, rec.BranchID, rec.BaseSnapID, rec.BaseSnapID, rec.WriterPrincipal,
		string(invocationJSON), string(descriptorJSON), rec.HlcWallMs, rec.HlcCounter,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
		return 0, fmt.Errorf("%w: tx_log: %w", ErrCommit, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%w: tx_seq: %w", ErrCommit, err)
	}
	return id, nil
}
