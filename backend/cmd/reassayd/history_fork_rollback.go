package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/reassay/reassay/internal/gateway"
	historypkg "github.com/reassay/reassay/internal/history"
	"github.com/reassay/reassay/internal/store"
)

func (b *storeBackend) Fork(ctx context.Context, p gateway.ForkParams) (gateway.ForkResult, error) {
	if p.SnapID == "" || p.TargetMountPath == "" {
		return gateway.ForkResult{}, gateway.NewError(gateway.ErrInvalidParams, nil)
	}
	// TODO: Authorizer — verify principal_token; for now require non-empty agent plane token.
	if p.PrincipalToken == "" {
		return gateway.ForkResult{}, gateway.NewError(gateway.ErrUnauthenticated, nil)
	}
	src, err := store.LoadSnapshot(ctx, b.sql, "", p.SnapID)
	if err != nil {
		return gateway.ForkResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, map[string]any{"snap_id": p.SnapID})
	}
	taken, err := store.MountPathTaken(ctx, b.sql, src.WpID, p.TargetMountPath)
	if err != nil {
		b.log.Warn("history.fork mount check", "err", err)
		return gateway.ForkResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if taken {
		return gateway.ForkResult{}, gateway.NewError(gateway.ErrMountPathCollision, map[string]any{
			"target_mount_path": p.TargetMountPath,
		})
	}
	parentBranch, err := store.FindBranchForSnap(ctx, b.sql, src.WpID, p.SnapID)
	if err != nil {
		return gateway.ForkResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	plan, err := historypkg.Fork(historypkg.ForkInput{
		SourceSnapID:    p.SnapID,
		SourceRootTree:  src.RootTree,
		TargetMountPath: p.TargetMountPath,
	})
	if err != nil {
		if errors.Is(err, historypkg.ErrMountPathCollision) {
			return gateway.ForkResult{}, gateway.NewError(gateway.ErrMountPathCollision, nil)
		}
		return gateway.ForkResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	tx, err := b.sql.BeginTx(ctx)
	if err != nil {
		return gateway.ForkResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UnixMilli()
	if err := store.InsertForkBranchAndMount(ctx, tx, store.ForkPersist{
		WpID:              src.WpID,
		BranchID:          plan.BranchID,
		ParentBranchID:    parentBranch,
		CopyID:            plan.CopyID,
		SourceSnapID:      plan.SourceSnapID,
		TargetMountPath:   plan.TargetMountPath,
		CreatedHlcWallMs:  now,
		CreatedHlcCounter: 0,
	}); err != nil {
		if errors.Is(err, store.ErrFork) && containsCollision(err) {
			return gateway.ForkResult{}, gateway.NewError(gateway.ErrMountPathCollision, nil)
		}
		b.log.Warn("history.fork persist", "err", err)
		return gateway.ForkResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if err := tx.Commit(); err != nil {
		return gateway.ForkResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	b.publishSnapshotCommitted(plan.BranchID, plan.NewSnapID, 0, gateway.Hlc{WallMs: now, Counter: 0})
	return gateway.ForkResult{
		BranchID:    plan.BranchID,
		CopyMountID: plan.CopyID,
		NewSnapID:   plan.NewSnapID,
	}, nil
}

func containsCollision(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "mount path collision") || strings.Contains(msg, "UNIQUE")
}

func (b *storeBackend) RollbackTo(ctx context.Context, p gateway.RollbackParams) (gateway.RollbackResult, error) {
	if p.PrincipalToken == "" {
		return gateway.RollbackResult{}, gateway.NewError(gateway.ErrUnauthenticated, nil)
	}
	if p.Object.Kind != "workspace" && p.Object.Kind != "both" {

		if p.Object.Kind == "conversation" {
			return gateway.RollbackResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{
				"reason": "conversation-only rollback not wired; use kind workspace|both",
			})
		}
		return gateway.RollbackResult{}, gateway.NewError(gateway.ErrInvalidParams, nil)
	}
	wpID := p.Object.Ref
	if wpID == "" {
		return gateway.RollbackResult{}, gateway.NewError(gateway.ErrInvalidParams, nil)
	}
	ok, err := store.WorkspaceExists(ctx, b.sql, wpID)
	if err != nil || !ok {
		return gateway.RollbackResult{}, gateway.NewError(gateway.ErrUnknownWorkspace, map[string]any{"wp_id": wpID})
	}
	branches, err := store.LoadBranches(ctx, b.sql, wpID)
	if err != nil || len(branches) == 0 {
		return gateway.RollbackResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}

	branch := branches[0]
	for _, br := range branches {
		if br.ParentBranchID == "" {
			branch = br
			break
		}
	}
	history, err := store.LoadTxLogRows(ctx, b.sql, store.TxLogFilter{WpID: wpID, BranchID: branch.BranchID})
	if err != nil {
		return gateway.RollbackResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	targetRow, err := resolveRollbackTarget(p.Target, history)
	if err != nil {
		if code, ok := mapHistoryErr(err); ok {
			return gateway.RollbackResult{}, gateway.NewError(code, map[string]any{"reason": err.Error()})
		}
		return gateway.RollbackResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, map[string]any{"reason": err.Error()})
	}
	headSnap, err := store.LoadSnapshot(ctx, b.sql, wpID, branch.HeadSnapID)
	if err != nil {
		return gateway.RollbackResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, map[string]any{"snap_id": branch.HeadSnapID})
	}
	targetSnap, err := store.LoadSnapshot(ctx, b.sql, wpID, targetRow.NewSnapID)
	if err != nil {
		return gateway.RollbackResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, map[string]any{"snap_id": targetRow.NewSnapID})
	}
	loader := b.casLoader()
	plan, err := historypkg.RollbackTo(loader, historypkg.RollbackInput{
		BranchID:       branch.BranchID,
		HeadSnapID:     branch.HeadSnapID,
		Target:         targetRow,
		History:        history,
		HeadRootTree:   headSnap.RootTree,
		TargetRootTree: targetSnap.RootTree,
	})
	if err != nil {
		if errors.Is(err, historypkg.ErrStaleBranch) {
			return gateway.RollbackResult{}, gateway.NewError(gateway.ErrStaleBranch, nil)
		}
		if code, ok := mapHistoryErr(err); ok {
			return gateway.RollbackResult{}, gateway.NewError(code, map[string]any{"reason": err.Error()})
		}
		b.log.Warn("history.rollback_to plan", "err", err)
		return gateway.RollbackResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if len(plan.CrossedIrreversible) > 0 {
		required := shortSnapID(targetRow.NewSnapID)
		if strings.TrimSpace(p.TypedConfirmation) == "" {
			return gateway.RollbackResult{}, gateway.NewError(gateway.ErrCrossesIrreversible, map[string]any{"crossed_irreversible": plan.CrossedIrreversible, "required_confirmation": required})
		}
		if strings.TrimSpace(p.TypedConfirmation) != required {
			return gateway.RollbackResult{}, gateway.NewError(gateway.ErrConfirmationMismatch, map[string]any{"required_confirmation": required})
		}
	}
	now := time.Now().UnixMilli()
	root := make([]byte, len(targetSnap.RootTree))
	copy(root, targetSnap.RootTree[:])
	tx, err := b.sql.BeginTx(ctx)
	if err != nil {
		return gateway.RollbackResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	defer func() { _ = tx.Rollback() }()
	commitRes, err := store.CommitTxLog(ctx, tx, store.TxCommit{
		WpID:            wpID,
		BranchID:        branch.BranchID,
		BaseSnapID:      branch.HeadSnapID,
		NewSnapID:       plan.NewSnapID,
		WriterPrincipal: "rollback",
		HlcWallMs:       now,
		HlcCounter:      0,
		RootTreeSHA256:  root,
		CompensationOps: plan.Ops,
		IsReversible:    1,
	})
	if err != nil {
		if errors.Is(err, store.ErrStaleBranchHead) {
			return gateway.RollbackResult{}, gateway.NewError(gateway.ErrStaleBranch, nil)
		}
		b.log.Warn("history.rollback_to commit", "err", err)
		return gateway.RollbackResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if err := tx.Commit(); err != nil {
		return gateway.RollbackResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	b.publishSnapshotCommitted(branch.BranchID, plan.NewSnapID, commitRes.TxSeq, gateway.Hlc{WallMs: now, Counter: 0})
	crossed := make([]gateway.TxLogRow, 0, len(plan.CrossedIrreversible))
	for _, r := range plan.CrossedIrreversible {
		ids := r.InvocationIDs
		if ids == nil {
			ids = []string{}
		}
		rev := 0
		if r.IsReversible {
			rev = 1
		}
		crossed = append(crossed, gateway.TxLogRow{
			TxSeq:            r.TxSeq,
			BranchID:         r.BranchID,
			HlcWallMs:        r.HlcWallMs,
			HlcCounter:       int64(r.HlcCounter),
			BaseSnapID:       r.BaseSnapID,
			NewSnapID:        r.NewSnapID,
			WriterPrincipal:  r.WriterPrincipal,
			IsReversible:     rev,
			ChangedPathCount: r.ChangedPathCount,
			InvocationIDs:    ids,
		})
	}
	return gateway.RollbackResult{
		NewSnapID:           plan.NewSnapID,
		CrossedIrreversible: crossed,
	}, nil
}

func resolveRollbackTarget(t gateway.RollbackTarget, history []historypkg.TxLogRow) (historypkg.TxLogRow, error) {
	if t.TxSeq != nil {
		for _, r := range history {
			if r.TxSeq == *t.TxSeq {
				return r, nil
			}
		}
		return historypkg.TxLogRow{}, historypkg.ErrMissingHistory
	}
	if t.Hlc != nil {
		ref := historypkg.SnapRef{Hlc: historypkg.Hlc{WallMs: t.Hlc.WallMs, Counter: uint32(t.Hlc.Counter)}}
		snap, err := historypkg.ResolveSnapRef(ref, history)
		if err != nil {
			return historypkg.TxLogRow{}, err
		}
		for _, r := range history {
			if r.NewSnapID == snap {
				return r, nil
			}
		}
		return historypkg.TxLogRow{}, historypkg.ErrMissingHistory
	}
	return historypkg.TxLogRow{}, fmt.Errorf("rollback target requires tx_seq or hlc")
}

func shortSnapID(snapID string) string {
	if len(snapID) <= 12 {
		return snapID
	}
	return snapID[:12]
}
