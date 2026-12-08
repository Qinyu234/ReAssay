package gateway

import (
	"context"
	"encoding/json"

	"github.com/reassay/reassay/internal/preset"
)

func (s *Server) invoke(ctx context.Context, method string, params json.RawMessage) (any, error) {
	switch method {
	case "tools/list":
		var p struct {
			PrincipalToken string `json:"principal_token,omitempty"`
		}
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return map[string]any{"tools": preset.ToolDefs()}, nil
	case "tools/call":
		var p PresetParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.Preset(ctx, p)
	case "workspace.list_roots":
		var p ListRootsParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.ListRoots(ctx, p)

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
	case "eh.replay":
		var p ReplayParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.Replay(ctx, p)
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

	case "session.create":
		var p SessionCreateParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.CreateSession(ctx, p)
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
	case "session.resume":
		var p SessionResumeParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.ResumeSession(ctx, p)
	case "session.compact":
		var p SessionCompactParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.CompactSession(ctx, p)
	case "session.append":
		var p SessionAppendParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.AppendSession(ctx, p)
	case "session.read":
		var p SessionReadParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		if _, err := ParsePage(p.Limit, p.Cursor); err != nil {
			return nil, err
		}
		return s.backend.ReadSession(ctx, p)
	case "session.grep":
		var p SessionGrepParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		if _, err := ParsePage(p.Limit, p.Cursor); err != nil {
			return nil, err
		}
		return s.backend.GrepSession(ctx, p)
	case "session.glob":
		var p SessionGlobParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		if _, err := ParsePage(p.Limit, p.Cursor); err != nil {
			return nil, err
		}
		return s.backend.GlobSession(ctx, p)
	case "session.archive":
		var p SessionArchiveParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.ArchiveSession(ctx, p)
	case "context.create":
		var p ContextCreateParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.CreateContext(ctx, p)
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
		if _, err := ParsePage(p.Limit, p.Cursor); err != nil {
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
	case "context.archive":
		var p ContextArchiveParams
		if err := paramsFor(params, &p); err != nil {
			return nil, err
		}
		return s.backend.ArchiveContext(ctx, p)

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

func entityOf(method string) string {
	if i := len("meta."); len(method) > i {
		trimmed := method[i:]
		if j := indexByte(trimmed, '.'); j > 0 {
			return trimmed[:j]
		}
	}
	return ""
}

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}
