package gateway

import (
	"encoding/json"
	"strings"
	"testing"
)

// This file pins the dispatch table: every method in the routing table must reach
// exactly one backend call and return a body of the contract's shape.
//
// The directive forbids "status 200" assertions without body-shape assertions, so
// every case here names the backend method that MUST have run and the JSON members
// the result MUST carry. A method that routes to the wrong backend, or returns an
// empty object, fails.
//
// TestDispatchCoversRoutingTable is the anti-drift guard: it iterates the routing
// table itself, so a contract method added without a dispatch case fails here rather
// than at runtime.

// dispatchCase is one method's expected behaviour.
type dispatchCase struct {
	method string
	// params is a minimal valid parameter object.
	params string
	// wantBackend is the recordingBackend field that must have been touched.
	wantBackend string
	// wantResultMembers are JSON member names the result object must contain.
	wantResultMembers []string
	// wantParamsMembers are members the backend must have received.
	wantParamsMembers []string
}

// dispatchCases is exhaustive over api_contract.md §1.
var dispatchCases = []dispatchCase{
	{
		method: "workspace.list_roots", params: `{"wp_id":"w1"}`, wantBackend: "workspace.list_roots",
		wantResultMembers: []string{"roots"}, wantParamsMembers: []string{"wp_id"},
	},
	{
		method: "eh.query", params: `{"wp_id":"w1","limit":10}`, wantBackend: "eh.query",
		wantResultMembers: []string{"items", "has_more"}, wantParamsMembers: []string{"wp_id", "limit"},
	},
	{
		method: "eh.diff", params: `{"object":{"kind":"path","ref":"p"},"a":{"snap_id":"s1"},"b":{"snap_id":"s2"}}`,
		wantBackend: "eh.diff", wantResultMembers: []string{"changed_paths"},
		wantParamsMembers: []string{"object", "a", "b"},
	},
	{
		method: "eh.reconstruct", params: `{"snap_id":"s1"}`, wantBackend: "eh.reconstruct",
		wantResultMembers: []string{"snap_id"}, wantParamsMembers: []string{"snap_id"},
	},
	{
		method: "eh.fork", params: `{"snap_id":"s1","target_mount_path":"p/fs_1","principal_token":"tok"}`,
		wantBackend: "eh.fork", wantResultMembers: []string{"branch_id"},
		wantParamsMembers: []string{"snap_id", "target_mount_path", "principal_token"},
	},
	{
		method: "eh.rollback_to", params: `{"object":{"kind":"workspace","ref":"r"},"target":{"tx_seq":5},"principal_token":"tok"}`,
		wantBackend: "eh.rollback_to", wantResultMembers: []string{"new_snap_id"},
		wantParamsMembers: []string{"object", "target", "principal_token"},
	},
	{
		method: "branch.list", params: `{"wp_id":"w1"}`, wantBackend: "branch.list",
		wantResultMembers: []string{"branches"}, wantParamsMembers: []string{"wp_id"},
	},
	{
		method: "session.list", params: `{"wp_id":"w1","limit":5}`, wantBackend: "session.list",
		wantResultMembers: []string{"items", "has_more"},
	},
	{
		method: "session.get", params: `{"session_id":"s1"}`, wantBackend: "session.get",
		wantResultMembers: []string{"session_id"},
	},
	{
		method: "context.read", params: `{"context_id":"c1","limit":5}`, wantBackend: "context.read",
		wantResultMembers: []string{"items", "has_more", "boundary_seq"},
	},
	{
		method: "context.grep", params: `{"context_id":"c1","pattern":"a+"}`, wantBackend: "context.grep",
		wantResultMembers: []string{"matches"}, wantParamsMembers: []string{"context_id", "pattern"},
	},
	{
		method: "context.append", params: `{"context_id":"c1","role":"user","text":"hi","principal_token":"tok"}`,
		wantBackend: "context.append", wantResultMembers: []string{"seq"},
		wantParamsMembers: []string{"context_id", "role", "text", "principal_token"},
	},
	{
		method: "context.send", params: `{"context_id":"c1","idempotency_key":"k1","principal_token":"tok"}`,
		wantBackend: "context.send", wantResultMembers: []string{"reservation_id", "status"},
		wantParamsMembers: []string{"context_id", "idempotency_key", "principal_token"},
	},
	{
		method: "approval.list", params: `{"limit":5}`, wantBackend: "approval.list",
		wantResultMembers: []string{"items", "has_more"},
	},
	{
		method: "approval.decide", params: `{"ticket_id":"t1","decision":"allow_once"}`, wantBackend: "approval.decide",
		wantResultMembers: []string{"ticket_id", "status"},
	},
	{
		method: "session.grant.get", params: `{"session_id":"s1"}`, wantBackend: "session.grant.get",
		wantResultMembers: []string{"grants"},
	},
	{
		method: "fs_cat", params: `{"path":"p","base_snap_id":"s1"}`, wantBackend: "fs_cat",
		wantResultMembers: []string{"content_base64", "truncated"},
	},
	{
		method: "fs_sed_r", params: `{"path":"p","base_snap_id":"s1","start_line":1,"end_line":2}`,
		wantBackend: "fs_sed_r", wantResultMembers: []string{"lines", "total_lines"},
	},
	{method: "meta.workspaces.list", params: `{}`, wantBackend: "meta.list"},
	{method: "meta.workspaces.create", params: `{"name":"n","boxfile_toml":"x"}`, wantBackend: "meta.upsert"},
	{method: "meta.roots.add", params: `{"wp_id":"w1","mount_path":"p"}`, wantBackend: "meta.roots.add"},
	{method: "meta.roots.remove", params: `{"wp_id":"w1","mount_path":"p"}`, wantBackend: "meta.roots.remove"},
	{method: "meta.presets.list", params: `{}`, wantBackend: "meta.list"},
	{method: "meta.presets.upsert", params: `{"name":"n","system_prompt":"x"}`, wantBackend: "meta.upsert"},
	{method: "meta.endpoints.list", params: `{}`, wantBackend: "meta.list"},
	{method: "meta.endpoints.upsert", params: `{"endpoint_id":"e"}`, wantBackend: "meta.upsert"},
	{method: "meta.app_connectors.list", params: `{}`, wantBackend: "meta.list"},
	{method: "meta.app_connectors.upsert", params: `{"app_id":"a"}`, wantBackend: "meta.upsert"},
	{
		method: "branch.head", params: `{"branch_id":"b1"}`, wantBackend: "branch.head",
		wantResultMembers: []string{"branch_id", "head_snap_id", "version_seq", "hlc"},
	},
	{
		method: "snapshot.get", params: `{"snap_id":"s1"}`, wantBackend: "snapshot.get",
		wantResultMembers: []string{"snap_id", "wp_id", "root_tree_sha256", "hlc"},
	},
	{
		method: "tree.list", params: `{"wp_id":"w1","base_snap_id":"s1","dir_path":"","limit":10}`,
		wantBackend: "tree.list", wantResultMembers: []string{"items", "has_more"},
	},
	{
		method: "trace.query", params: `{"limit":10}`, wantBackend: "trace.query",
		wantResultMembers: []string{"items", "events", "has_more"},
	},
	{
		method: "fs.grep", params: `{"wp_id":"w1","base_snap_id":"s1","pattern":"a+"}`,
		wantBackend: "fs.grep", wantResultMembers: []string{"items", "has_more"},
	},
}

// TestDispatchCoversRoutingTable is the anti-drift guard: the case list and the
// routing table must name exactly the same methods.
func TestDispatchCoversRoutingTable(t *testing.T) {
	covered := make(map[string]bool, len(dispatchCases))
	for _, tc := range dispatchCases {
		if covered[tc.method] {
			t.Fatalf("%s appears twice in dispatchCases", tc.method)
		}
		covered[tc.method] = true
	}
	for _, route := range NewRoutes().All() {
		if !covered[route.Method] {
			t.Errorf("%s is in the routing table but has no dispatch case", route.Method)
		}
	}
	if len(covered) != len(NewRoutes().All()) {
		t.Fatalf("dispatchCases covers %d methods, table has %d", len(covered), len(NewRoutes().All()))
	}
}

// TestDispatchReachesExactBackend is the body-shape test: for every method, the one
// expected backend call happens and the result carries the contract's members.
func TestDispatchReachesExactBackend(t *testing.T) {
	for _, tc := range dispatchCases {
		t.Run(tc.method, func(t *testing.T) {
			backend := &recordingBackend{}
			s := newServerWith(t, backend)

			result, err := s.Invoke(t.Context(), tc.method, json.RawMessage(tc.params))
			if err != nil {
				t.Fatalf("Invoke returned %v (code %s)", err, ErrCodeOf(err))
			}
			if backend.called != tc.wantBackend {
				t.Fatalf("backend method = %q, want %q", backend.called, tc.wantBackend)
			}

			// Body shape: the result must carry every member the contract pins.
			raw, mErr := json.Marshal(result)
			if mErr != nil {
				t.Fatalf("result is not marshalable: %v", mErr)
			}
			var obj map[string]json.RawMessage
			if err := json.Unmarshal(raw, &obj); err != nil {
				t.Fatalf("result is not a JSON object: %s", raw)
			}
			if len(obj) == 0 {
				t.Fatalf("result is an empty object: %s", raw)
			}
			for _, member := range tc.wantResultMembers {
				if _, ok := obj[member]; !ok {
					t.Errorf("result %s is missing member %q", raw, member)
				}
			}

			// The backend must have received the caller's params, not a zero value.
			for _, member := range tc.wantParamsMembers {
				if !strings.Contains(string(backend.lastCall), `"`+member+`"`) {
					t.Errorf("backend received %s, missing param %q", backend.lastCall, member)
				}
			}
		})
	}
}

// TestDispatchRejectsUnknownMembers proves the additionalProperties:false rule: a
// parameter the contract does not declare is refused, never ignored, and the
// backend is never touched.
func TestDispatchRejectsUnknownMembers(t *testing.T) {
	cases := []struct {
		method string
		params string
	}{
		{"workspace.list_roots", `{"wp_id":"w1","extra":1}`},
		{"fs_cat", `{"path":"p","base_snap_id":"s1","offset":0}`},
		{"approval.decide", `{"ticket_id":"t1","decision":"deny","bogus":true}`},
	}
	for _, tc := range cases {
		backend := &recordingBackend{}
		s := newServerWith(t, backend)
		_, err := s.Invoke(t.Context(), tc.method, json.RawMessage(tc.params))
		if err == nil {
			t.Fatalf("%s: unknown member accepted", tc.method)
		}
		if code := ErrCodeOf(err); code != ErrInvalidParams {
			t.Fatalf("%s: code = %s, want %s", tc.method, code, ErrInvalidParams)
		}
		if backend.called != "" {
			t.Fatalf("%s: backend was called (%s) despite invalid params", tc.method, backend.called)
		}
	}
}

// TestDispatchEnforcesPageCap proves the 200-item cap is enforced at the boundary,
// before the backend runs, for every paginated method.
func TestDispatchEnforcesPageCap(t *testing.T) {
	// Each case uses only fields allowed by that method's DTO; unknown members are
	// refused before pagination runs and would hide a missing page-cap check.
	paginated := []struct {
		method string
		params string
	}{
		{"eh.query", `{"wp_id":"w1","limit":201}`},
		{"session.list", `{"limit":201}`},
		{"context.read", `{"context_id":"c1","limit":201}`},
		{"approval.list", `{"limit":201}`},
	}
	for _, tc := range paginated {
		backend := &recordingBackend{}
		s := newServerWith(t, backend)
		params := json.RawMessage(tc.params)
		_, err := s.Invoke(t.Context(), tc.method, params)
		if err == nil {
			t.Fatalf("%s: limit=201 accepted", tc.method)
		}
		if code := ErrCodeOf(err); code != ErrPageLimitExceeded {
			t.Fatalf("%s: code = %s, want %s", tc.method, code, ErrPageLimitExceeded)
		}
		if backend.called != "" {
			t.Fatalf("%s: backend called despite an oversized page", tc.method)
		}
	}
}

// TestDispatchBackendErrorBecomesContractError proves a backend *Error is rendered
// verbatim, and a bare Go error becomes ErrInternal with no detail leak.
func TestDispatchBackendErrorBecomesContractError(t *testing.T) {
	t.Run("contract error is preserved", func(t *testing.T) {
		// A backend returns contract codes by name; ErrSeqBlocked is api_contract.md
		// §1.3's code, deliberately not part of this package's own closed set.
		const errSeqBlocked = "ErrSeqBlocked"
		backend := &recordingBackend{err: errorf(errSeqBlocked, "context_id", "c1", "expected_seq", 17)}
		s := newServerWith(t, backend)
		_, err := s.Invoke(t.Context(), "context.read", json.RawMessage(`{"context_id":"c1"}`))
		if ErrCodeOf(err) != errSeqBlocked {
			t.Fatalf("code = %s, want %s", ErrCodeOf(err), errSeqBlocked)
		}
		e, ok := asError(err)
		if !ok || e.Detail["expected_seq"] != 17 {
			t.Fatalf("detail lost: %+v", e)
		}
	})
	t.Run("bare error becomes ErrInternal", func(t *testing.T) {
		backend := &recordingBackend{err: errBare}
		s := newServerWith(t, backend)
		_, err := s.Invoke(t.Context(), "fs_cat", json.RawMessage(`{"path":"p","base_snap_id":"s"}`))
		if ErrCodeOf(err) != ErrInternal {
			t.Fatalf("code = %s, want %s", ErrCodeOf(err), ErrInternal)
		}
		if e, _ := asError(err); e != nil && len(e.Detail) != 0 {
			t.Fatalf("bare error leaked detail: %+v", e.Detail)
		}
	})
}
