package gateway

import (
	"context"
	"encoding/json"
	"errors"
)

// This file is the ONE dispatch table. Both planes and both transports (POST /rpc
// and, later, an MCP stdio adapter) resolve methods here, so a method cannot be
// reachable on one transport and not the other.
//
// Adapter seam (deferred dependency, protocol_authority.md item 9): the MCP Go SDK
// is not imported yet. When it is adopted, mcp.AddReceivingCustomMethod is
// registered for each method in Routes.All() and its handler calls Invoke (see
// seam.go) with the same (method, params) the HTTP path uses. Nothing else needs to
// change: no method logic lives in the HTTP layer.

// invoke is the table itself. Each case is one contract method: decode typed
// params, call exactly one backend method, return its result.
//
// invariant: every method in Routes.All() has a case here. A missing case is
// caught by TestDispatchCoversRoutingTable, which iterates the routing table and
// asserts each method is reachable (not ErrUnknownMethod).
func (s *Server) invoke(ctx context.Context, method string, params json.RawMessage) (any, error) {
	switch method {
	case "workspace.list_roots":
		var p ListRootsParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.ListRoots(ctx, p)

	// ---------------------------------------------------------------- §1.2
	case "eh.query":
		var p QueryParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		if _, err := ParsePage(p.Limit, p.Cursor); err != nil {
			return nil, err
		}
		return s.backend.Query(ctx, p)
	case "eh.diff":
		var p DiffParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.Diff(ctx, p)
	case "eh.reconstruct":
		var p ReconstructParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.Reconstruct(ctx, p)
	case "eh.fork":
		var p ForkParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.Fork(ctx, p)
	case "eh.rollback_to":
		var p RollbackParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.RollbackTo(ctx, p)
	case "branch.list":
		var p ListBranchesParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.ListBranches(ctx, p)

	// ---------------------------------------------------------------- §1.3
	case "session.list":
		var p ListSessionsParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		if _, err := ParsePage(p.Limit, p.Cursor); err != nil {
			return nil, err
		}
		return s.backend.ListSessions(ctx, p)
	case "session.get":
		var p GetSessionParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.GetSession(ctx, p)
	case "context.read":
		var p ReadParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		if _, err := ParsePage(p.Limit, p.Cursor); err != nil {
			return nil, err
		}
		return s.backend.Read(ctx, p)
	case "context.grep":
		var p GrepParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.Grep(ctx, p)
	case "context.append":
		var p AppendParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.Append(ctx, p)
	case "context.send":
		var p SendParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.Send(ctx, p)

	// ---------------------------------------------------------------- §1.4
	case "approval.list":
		var p ListTicketsParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		if _, err := ParsePage(p.Limit, p.Cursor); err != nil {
			return nil, err
		}
		return s.backend.ListTickets(ctx, p)
	case "approval.decide":
		var p DecideParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.Decide(ctx, p)
	case "session.grant.get":
		var p GetGrantsParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.GetGrants(ctx, p)

	// ---------------------------------------------------------------- §1.5
	case "fs_cat":
		var p CatParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.Cat(ctx, p)
	case "fs_sed_r":
		var p SedRangeParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.SedRange(ctx, p)

	// ---------------------------------------------------------------- §1.6
	case "meta.workspaces.list", "meta.presets.list", "meta.endpoints.list", "meta.app_connectors.list":
		return s.backend.MetaList(ctx, MetaListParams{Entity: entityOf(method)})
	case "meta.workspaces.create", "meta.presets.upsert", "meta.endpoints.upsert", "meta.app_connectors.upsert":
		var p MetaUpsertParams
		if err := decodeMetaBody(params, &p.Body); err != nil {
			return nil, err
		}
		p.Entity = entityOf(method)
		return s.backend.MetaUpsert(ctx, p)
	case "meta.roots.add", "meta.roots.remove":
		var p MetaRootParams
		if err := decodeMetaBody(params, &p.Body); err != nil {
			return nil, err
		}
		p.Entity = entityOf(method)
		if method == "meta.roots.add" {
			return s.backend.MetaAddRoot(ctx, p)
		}
		return s.backend.MetaRemoveRoot(ctx, p)

	case "branch.head":
		var p BranchHeadParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.BranchHead(ctx, p)
	case "snapshot.get":
		var p SnapshotGetParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.SnapshotGet(ctx, p)
	case "tree.list":
		var p TreeListParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		if _, err := ParsePage(p.Limit, p.Cursor); err != nil {
			return nil, err
		}
		return s.backend.TreeList(ctx, p)
	case "trace.query":
		var p TraceQueryParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		if _, err := ParsePage(p.Limit, p.Cursor); err != nil {
			return nil, err
		}
		return s.backend.TraceQuery(ctx, p)
	case "fs.grep":
		var p FsGrepParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		if _, err := ParsePage(p.Limit, p.Cursor); err != nil {
			return nil, err
		}
		return s.backend.FsGrep(ctx, p)
	}
	return nil, errorf(ErrUnknownMethod, "method", method)
}

// decodeMetaBody captures the raw upsert body: §1.6 pins the DDL columns, not a
// wire type, so the gateway forwards the object unchanged and the store is the
// only validator. Both meta DTOs carry the same Body field, so one helper serves
// both call sites.
func decodeMetaBody(params json.RawMessage, body *json.RawMessage) *Error {
	var raw json.RawMessage
	if err := json.Unmarshal(params, &raw); err != nil {
		return errorf(ErrInvalidParams, "reason", "meta body is not an object")
	}
	if len(raw) == 0 || raw[0] != '{' {
		return errorf(ErrInvalidParams, "reason", "meta body must be an object")
	}
	*body = raw
	return nil
}

// entityOf maps a meta method to the DDL table stem it operates on.
func entityOf(method string) string {
	if i := len("meta."); len(method) > i {
		trimmed := method[i:]
		if j := indexByte(trimmed, '.'); j > 0 {
			return trimmed[:j]
		}
	}
	return ""
}

// indexByte is strings.IndexByte without the import churn in this file.
func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

// errNotImplemented is the NullBackend's refusal: the method is in the table but
// no store is wired yet. It maps to the contract's unknown-class error.
var errNotImplemented = errors.New("backend method not implemented")
