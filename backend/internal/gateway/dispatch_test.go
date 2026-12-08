package gateway

import (
	"encoding/json"
	"strings"
	"testing"
)

type dispatchCase struct {
	method string

	params string

	wantBackend string

	wantResultMembers []string

	wantParamsMembers []string
}

var dispatchCases = []dispatchCase{
	{
		method: "workspace.list_roots", params: `{"wp_id":"w1"}`, wantBackend: "workspace.list_roots",
		wantResultMembers: []string{"roots"}, wantParamsMembers: []string{"wp_id"},
	},
	{
		method: "history.query", params: `{"wp_id":"w1","limit":10}`, wantBackend: "history.query",
		wantResultMembers: []string{"items", "has_more"}, wantParamsMembers: []string{"wp_id", "limit"},
	},
	{
		method: "history.read_time", params: `{"wp_id":"w1","branch_id":"b1"}`, wantBackend: "history.read_time",
		wantResultMembers: []string{"branch_id", "snap_id", "tx_seq", "hlc"},
		wantParamsMembers: []string{"wp_id", "branch_id"},
	},
	{
		method: "history.diff", params: `{"object":{"kind":"path","ref":"p"},"a":{"snap_id":"s1"},"b":{"snap_id":"s2"}}`,
		wantBackend: "history.diff", wantResultMembers: []string{"changed_paths"},
		wantParamsMembers: []string{"object", "a", "b"},
	},
	{
		method: "history.reconstruct", params: `{"snap_id":"s1"}`, wantBackend: "history.reconstruct",
		wantResultMembers: []string{"snap_id"}, wantParamsMembers: []string{"snap_id"},
	},
	{
		method: "history.fork", params: `{"snap_id":"s1","target_mount_path":"p/fs_1","principal_token":"tok"}`,
		wantBackend: "history.fork", wantResultMembers: []string{"branch_id"},
		wantParamsMembers: []string{"snap_id", "target_mount_path", "principal_token"},
	},
	{
		method: "history.rollback_to", params: `{"object":{"kind":"workspace","ref":"r"},"target":{"tx_seq":5},"principal_token":"tok"}`,
		wantBackend: "history.rollback_to", wantResultMembers: []string{"new_snap_id"},
		wantParamsMembers: []string{"object", "target", "principal_token"},
	},
	{
		method: "history.record_irreversible", params: `{"wp_id":"w1","branch_id":"b1","base_snap_id":"s1","descriptor":"pay","invocation_ids":["i1"]}`,
		wantBackend:       "history.record_irreversible",
		wantResultMembers: []string{"new_snap_id", "tx_seq", "hlc"},
		wantParamsMembers: []string{"wp_id", "branch_id", "base_snap_id", "descriptor", "invocation_ids"},
	},
	{
		method: "branch.list", params: `{"wp_id":"w1"}`, wantBackend: "branch.list",
		wantResultMembers: []string{"branches"}, wantParamsMembers: []string{"wp_id"},
	},
	{
		method: "session.create", params: `{"wp_id":"w1","branch_id":"b1","preset_id":"p1","grant_id":"g1","model_spec":{"provider":"ollama","endpoint_id":"e1","model_id":"qwen3.5:4b"},"context_id":"ctx-1"}`, wantBackend: "session.create",
		wantResultMembers: []string{"session_id", "active_context_id"}, wantParamsMembers: []string{"context_id"},
	},
	{
		method: "session.append", params: `{"session_id":"s1","kind":"referenced","context_id":"c1","from_seq":1,"to_seq":2,"label":"name","provenance_json":{"source":"test"}}`, wantBackend: "session.append",
		wantResultMembers: []string{"session_seq"}, wantParamsMembers: []string{"session_id", "kind", "context_id", "from_seq", "to_seq", "label", "provenance_json"},
	},
	{
		method: "session.read", params: `{"session_id":"s1","from":1,"cursor":null,"limit":5}`, wantBackend: "session.read",
		wantResultMembers: []string{"items", "has_more"}, wantParamsMembers: []string{"session_id", "from", "limit"},
	},
	{
		method: "session.grep", params: `{"session_id":"s1","pattern":"a+","limit":5}`, wantBackend: "session.grep",
		wantResultMembers: []string{"items", "has_more"}, wantParamsMembers: []string{"session_id", "pattern", "limit"},
	},
	{
		method: "session.glob", params: `{"session_id":"s1","pattern":"a+","limit":5}`, wantBackend: "session.glob",
		wantResultMembers: []string{"items", "has_more"}, wantParamsMembers: []string{"session_id", "pattern", "limit"},
	},
	{
		method: "session.archive", params: `{"session_id":"s1"}`, wantBackend: "session.archive",
		wantResultMembers: []string{"session_seq"}, wantParamsMembers: []string{"session_id"},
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
		method: "context.create", params: `{"preset_id":"p1"}`, wantBackend: "context.create",
		wantResultMembers: []string{"context_id"}, wantParamsMembers: []string{"preset_id"},
	},
	{
		method: "context.read", params: `{"context_id":"c1","limit":5}`, wantBackend: "context.read",
		wantResultMembers: []string{"items", "has_more", "boundary_seq"},
	},
	{
		method: "context.grep", params: `{"context_id":"c1","pattern":"a+","limit":5,"cursor":null}`, wantBackend: "context.grep",
		wantResultMembers: []string{"matches", "has_more"}, wantParamsMembers: []string{"context_id", "pattern", "limit"},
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
		method: "context.archive", params: `{"context_id":"c1"}`, wantBackend: "context.archive",
		wantResultMembers: []string{"seq"}, wantParamsMembers: []string{"context_id"},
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

			for _, member := range tc.wantParamsMembers {
				if !strings.Contains(string(backend.lastCall), `"`+member+`"`) {
					t.Errorf("backend received %s, missing param %q", backend.lastCall, member)
				}
			}
		})
	}
}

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

func TestDispatchEnforcesPageCap(t *testing.T) {

	paginated := []struct {
		method string
		params string
	}{
		{"history.query", `{"wp_id":"w1","limit":201}`},
		{"session.list", `{"limit":201}`},
		{"session.read", `{"session_id":"s1","limit":201}`},
		{"session.grep", `{"session_id":"s1","pattern":"a+","limit":201}`},
		{"session.glob", `{"session_id":"s1","pattern":"a+","limit":201}`},
		{"context.read", `{"context_id":"c1","limit":201}`},
		{"context.grep", `{"context_id":"c1","pattern":"a+","limit":201}`},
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

func TestDispatchBackendErrorBecomesContractError(t *testing.T) {
	t.Run("contract error is preserved", func(t *testing.T) {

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
