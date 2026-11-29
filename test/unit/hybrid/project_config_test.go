package hybrid

import (
	"strings"
	"testing"
)

func validRevision() map[string]any {
	return map[string]any{
		"system_prompt": "hybrid prompt",
		"provider":      map[string]string{"provider": "mock", "model": "mock"},
		"tools":         map[string]any{"allow_workspace_tools": false, "max_tool_rounds": 0},
	}
}

func revisionBody(name string, revision map[string]any) string {
	return requestBody(map[string]any{"name": name, "revision": revision})
}

func TestHybridProjectMembersWorkflowAndSessions(t *testing.T) {
	steps := []step{
		{name: "register_ws1", method: "POST", path: literalPath("/api/workspaces"), body: func(s *session) string {
			return requestBody(map[string]string{"name": "project-ws1", "root": s.impl.work})
		}, wantStatus: 201, check: func(t *testing.T, s *session, res response) { capture(t, s, res, "ws1", "id") }},
		{name: "register_ws2", method: "POST", path: literalPath("/api/workspaces"), body: func(s *session) string {
			return requestBody(map[string]string{"name": "project-ws2", "root": s.impl.work2})
		}, wantStatus: 201, check: func(t *testing.T, s *session, res response) { capture(t, s, res, "ws2", "id") }},
		{name: "register_ws3", method: "POST", path: literalPath("/api/workspaces"), body: func(s *session) string {
			return requestBody(map[string]string{"name": "project-ws3", "root": s.impl.work3})
		}, wantStatus: 201, check: func(t *testing.T, s *session, res response) { capture(t, s, res, "ws3", "id") }},
		{name: "create_project_a", method: "POST", path: literalPath("/api/projects"), body: bodyOf(`{"name":"alpha","description":"first"}`), wantStatus: 201, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "name", "alpha")
			capture(t, s, res, "p1", "id")
		}},
		{name: "create_project_b", method: "POST", path: literalPath("/api/projects"), body: bodyOf(`{"name":"beta","description":"second"}`), wantStatus: 201, check: func(t *testing.T, s *session, res response) {
			capture(t, s, res, "p2", "id")
		}},
		{name: "list_projects", method: "GET", path: literalPath("/api/projects"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			items, _ := field(res, "items")
			array, ok := items.([]any)
			if !ok || len(array) != 2 {
				t.Errorf("two projects expected, got %v", items)
			}
		}},
		{name: "get_empty_view", method: "GET", path: projectPath("p1", ""), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "members", []any{})
		}},
		{name: "patch_project", method: "PATCH", path: projectPath("p1", ""), body: bodyOf(`{"name":"alpha-renamed","description":"updated"}`), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "name", "alpha-renamed")
			expectField(t, res, "description", "updated")
		}},
		{name: "add_member_ws1", method: "POST", path: projectPath("p1", "/members"), body: func(s *session) string {
			return requestBody(map[string]any{"workspace_id": s.id("ws1"), "position": 0})
		}, wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "members.0.workspace_id", s.id("ws1"))
			expectField(t, res, "members.0.available", true)
			expectField(t, res, "members.0.name", "project-ws1")
		}},
		{name: "add_member_ws2_at_front", method: "POST", path: projectPath("p1", "/members"), body: func(s *session) string {
			return requestBody(map[string]any{"workspace_id": s.id("ws2"), "position": 0})
		}, wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "members.0.workspace_id", s.id("ws2"))
			expectField(t, res, "members.1.workspace_id", s.id("ws1"))
		}},
		{name: "duplicate_member", method: "POST", path: projectPath("p1", "/members"), body: func(s *session) string {
			return requestBody(map[string]any{"workspace_id": s.id("ws1"), "position": 2})
		}, wantStatus: 409, wantCode: "conflict"},
		{name: "unknown_member", method: "POST", path: projectPath("p1", "/members"), body: bodyOf(`{"workspace_id":"ws_unknown00000000","position":0}`), wantStatus: 404, wantCode: "not_found"},
		{name: "remove_member", method: "DELETE", path: func(s *session) string { return "/api/projects/" + s.id("p1") + "/members/" + s.id("ws2") }, wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "members", []any{map[string]any{"workspace_id": s.id("ws1"), "available": true, "name": "project-ws1"}})
		}},
		{name: "create_configuration", method: "POST", path: literalPath("/api/configurations"), body: bodyOf(revisionBody("workflow-config", validRevision())), wantStatus: 201, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "revisions.0.number", float64(1))
			capture(t, s, res, "cfg", "id")
		}},
		{name: "replace_workflow", method: "POST", path: projectPath("p1", "/workflow"), body: func(s *session) string {
			return requestBody(map[string]any{"configuration_id": s.id("cfg"), "revision": 1})
		}, wantStatus: 200, check: expectWorkflow("cfg"),
		},
		{name: "create_session_p1", method: "POST", path: literalPath("/api/sessions"), body: func(s *session) string {
			return requestBody(map[string]any{"title": "project-one", "project_id": s.id("p1"), "workspace_id": s.id("ws1")})
		}, wantStatus: 201, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "project_id", s.id("p1"))
			capture(t, s, res, "ses1", "id")
		}},
		{name: "create_session_p2", method: "POST", path: literalPath("/api/sessions"), body: func(s *session) string {
			return requestBody(map[string]any{"title": "project-two", "project_id": s.id("p2")})
		}, wantStatus: 201, check: func(t *testing.T, s *session, res response) {
			capture(t, s, res, "ses2", "id")
		}},
		{name: "project_view_sessions", method: "GET", path: projectPath("p1", ""), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			ids, ok := field(res, "session_ids")
			if ok {
				array, _ := ids.([]any)
				if len(array) != 1 || array[0] != s.id("ses1") {
					t.Errorf("session_ids: got %v, want [%s]", ids, s.id("ses1"))
				}
			}
			sessions, ok := field(res, "sessions")
			if ok {
				array, _ := sessions.([]any)
				if len(array) != 1 {
					t.Errorf("sessions: got %v", sessions)
				} else if item, ok := array[0].(map[string]any); !ok || item["id"] != s.id("ses1") {
					t.Errorf("sessions[0] missing session id: %v", array[0])
				}
			}
		}},
		{name: "filter_sessions_p1", method: "GET", path: func(s *session) string { return "/api/sessions?project_id=" + s.id("p1") }, wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			items, _ := field(res, "items")
			array, ok := items.([]any)
			if !ok || len(array) != 1 {
				t.Errorf("filter should return one session, got %v", items)
				return
			}
			item, _ := array[0].(map[string]any)
			if item["id"] != s.id("ses1") {
				t.Errorf("filter returned wrong session: %v", item)
			}
		}},
		{name: "filter_sessions_p2", method: "GET", path: func(s *session) string { return "/api/sessions?project_id=" + s.id("p2") }, wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "items.0.id", s.id("ses2"))
		}},
		{name: "filter_unknown_project", method: "GET", path: literalPath("/api/sessions?project_id=ses_does_not_exist"), wantStatus: 404, wantCode: "not_found"},
		{name: "filter_duplicate_project_id", method: "GET", path: func(s *session) string {
			return "/api/sessions?project_id=" + s.id("p1") + "&project_id=" + s.id("p2")
		}, wantStatus: 400, wantCode: "invalid_input"},
		{name: "negative_position", method: "POST", path: projectPath("p1", "/members"), body: func(s *session) string {
			return requestBody(map[string]any{"workspace_id": s.id("ws3"), "position": -1})
		}, wantStatus: 400, wantCode: "invalid_input"},
	}
	runScenario(t, "project_members_workflow_sessions", rawA, rawB, steps)
}

func expectWorkflow(key string) func(*testing.T, *session, response) {
	return func(t *testing.T, s *session, res response) {
		id := s.id(key)
		configID, ok := field(res, "active_configuration_id")
		if !ok {
			configID, ok = field(res, "configuration_id")
		}
		if !ok || configID != id {
			t.Errorf("active configuration should be %s, got %v in %s", id, configID, trimBody(res.body))
		}
		revision, ok := field(res, "active_revision")
		if !ok {
			revision, ok = field(res, "configuration_revision")
		}
		if !ok || revision != float64(1) {
			t.Errorf("active revision should be 1, got %v", revision)
		}
	}
}

func projectPath(key, suffix string) func(*session) string {
	return func(s *session) string { return "/api/projects/" + s.id(key) + suffix }
}

func TestHybridConfigurationRevisions(t *testing.T) {
	invalidProvider := map[string]any{
		"provider": map[string]string{"provider": "bogus", "model": "x"},
		"tools":    map[string]any{"allow_workspace_tools": false, "max_tool_rounds": 0},
	}
	tooManyRounds := map[string]any{
		"provider": map[string]string{"provider": "mock", "model": "mock"},
		"tools":    map[string]any{"allow_workspace_tools": true, "max_tool_rounds": 17},
	}
	steps := []step{
		{name: "list_empty", method: "GET", path: literalPath("/api/configurations"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "items", []any{})
		}},
		{name: "create", method: "POST", path: literalPath("/api/configurations"), body: bodyOf(revisionBody("cfg-one", validRevision())), wantStatus: 201, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "name", "cfg-one")
			expectField(t, res, "revisions.0.number", float64(1))
			expectField(t, res, "revisions.0.provider.provider", "mock")
			capture(t, s, res, "cfg", "id")
		}},
		{name: "get", method: "GET", path: configPath("cfg", ""), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "id", s.id("cfg"))
		}},
		{name: "add_revision", method: "POST", path: configPath("cfg", "/revisions"), body: bodyOf(requestBody(validRevision())), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			items, _ := field(res, "revisions")
			array, ok := items.([]any)
			if !ok || len(array) != 2 {
				t.Errorf("two revisions expected, got %v", items)
			}
			expectField(t, res, "revisions.1.number", float64(2))
		}},
		{name: "invalid_provider", method: "POST", path: literalPath("/api/configurations"), body: bodyOf(revisionBody("bad-provider", invalidProvider)), wantStatus: 400, wantCode: "invalid_input"},
		{name: "invalid_tool_rounds", method: "POST", path: literalPath("/api/configurations"), body: bodyOf(revisionBody("bad-tools", tooManyRounds)), wantStatus: 400, wantCode: "invalid_input"},
		{name: "invalid_name", method: "POST", path: literalPath("/api/configurations"), body: bodyOf(revisionBody(strings.Repeat("n", 121), validRevision())), wantStatus: 400, wantCode: "invalid_input"},
		{name: "missing_configuration", method: "GET", path: literalPath("/api/configurations/cfg_does_not_exist"), wantStatus: 404, wantCode: "not_found"},
	}
	runScenario(t, "configuration_revisions", rawA, rawB, steps)
}
