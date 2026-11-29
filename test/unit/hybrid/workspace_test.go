package hybrid

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestHybridWorkspaceCursorUndo(t *testing.T) {
	register := func(s *session) string {
		return requestBody(map[string]string{"name": "cursor-work", "root": s.impl.work})
	}
	write := func(name, text string) func(*session) string {
		return func(*session) string {
			return requestBody(map[string]string{"source": fmt.Sprintf("write %s --text %q", name, text)})
		}
	}
	steps := []step{
		{name: "register", method: "POST", path: literalPath("/api/workspaces"), body: register, wantStatus: 201, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "name", "cursor-work")
			expectPathField(t, s, res, "root")
			capture(t, s, res, "ws", "id")
		}},
		{name: "list_workspaces", method: "GET", path: literalPath("/api/workspaces"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "items.0.name", "cursor-work")
		}},
		{name: "get_workspace", method: "GET", path: func(s *session) string { return "/api/workspaces/" + s.id("ws") }, wantStatus: 200},
		{name: "execute_first", method: "POST", path: func(s *session) string { return "/api/workspaces/" + s.id("ws") + "/operations" }, body: write("a.txt", "alpha"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "status", "succeeded")
			expectField(t, res, "workspace_id", s.id("ws"))
			capture(t, s, res, "op1", "id")
			captureNumber(t, s, res, "seq1", "sequence")
		}},
		{name: "execute_second", method: "POST", path: func(s *session) string { return "/api/workspaces/" + s.id("ws") + "/operations" }, body: write("b.txt", "bravo"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			capture(t, s, res, "op2", "id")
		}},
		{name: "execute_third", method: "POST", path: func(s *session) string { return "/api/workspaces/" + s.id("ws") + "/operations" }, body: write("c.txt", "charlie"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			capture(t, s, res, "op3", "id")
		}},
		{name: "list_operations_page", method: "GET", path: func(s *session) string { return "/api/workspaces/" + s.id("ws") + "/operations?limit=2" }, wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			items, ok := field(res, "items")
			if !ok {
				return
			}
			array, ok := items.([]any)
			if !ok || len(array) != 2 {
				t.Errorf("page should contain two operations, got %v", items)
			}
			first, ok1 := field(res, "items.0.sequence")
			second, ok2 := field(res, "items.1.sequence")
			next, ok3 := field(res, "next_after")
			if !ok1 || !ok2 || !ok3 {
				t.Errorf("page cursors missing in %s", trimBody(res.body))
				return
			}
			a, aok := first.(float64)
			b, bok := second.(float64)
			c, cok := next.(float64)
			if !aok || !bok || !cok || a <= b || c != b {
				t.Errorf("page cursor invalid: items=%v next_after=%v", array, next)
				return
			}
			s.values["afterSeq"] = b
		}},
		{name: "list_operations_after", method: "GET", diffStatus: true, path: func(s *session) string {
			return fmt.Sprintf("/api/workspaces/%s/operations?after=%.0f&limit=2", s.id("ws"), s.number("afterSeq"))
		}, wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			items, _ := field(res, "items")
			array, ok := items.([]any)
			if !ok || len(array) != 1 {
				t.Errorf("page after=2 should contain one operation, got %v", items)
			}
			expectField(t, res, "next_after", float64(0))
		}},
		{name: "get_operation", method: "GET", path: opPath("op3", ""), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "id", s.id("op3"))
			expectField(t, res, "status", "succeeded")
		}},
		{name: "eligibility_latest", method: "GET", path: opPath("op3", "/eligibility"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "eligible", true)
		}},
		{name: "eligibility_stale_operation", method: "GET", path: opPath("op1", "/eligibility"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "eligible", false)
			if reason, ok := field(res, "reason"); !ok || reason == "" {
				t.Errorf("ineligible verdict needs a reason")
			}
		}},
		{name: "file_projection", method: "GET", path: func(s *session) string { return "/api/workspaces/" + s.id("ws") + "/files/c.txt?text=1" }, wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "state.exists", true)
			expectField(t, res, "state.kind", "file")
			expectField(t, res, "text", "charlie")
		}},
		{name: "undo_latest", method: "POST", path: opPath("op3", "/undo"), body: bodyOf("{}"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			if _, ok := field(res, "undo_of"); !ok {
				t.Logf("undo response has no undo_of field in %s", trimBody(res.body))
			}
		}},
		{name: "file_after_undo", method: "GET", path: func(s *session) string { return "/api/workspaces/" + s.id("ws") + "/files/c.txt" }, wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "state.exists", false)
		}},
	}
	runScenario(t, "workspace_cursor_undo", rawA, rawB, steps)
}

func TestHybridWorkspaceSafety(t *testing.T) {
	register := func(s *session) string {
		return requestBody(map[string]string{"name": "safety-work", "root": s.impl.root})
	}
	steps := []step{
		{name: "register", method: "POST", path: literalPath("/api/workspaces"), body: register, wantStatus: 201, check: func(t *testing.T, s *session, res response) {
			capture(t, s, res, "ws", "id")
		}},
		{name: "reject_shell_pipe", method: "POST", rejection: true, path: func(s *session) string { return "/api/workspaces/" + s.id("ws") + "/operations" }, body: bodyOf(`{"source":"echo hi | sh"}`), check: rejectOperation},
		{name: "reject_parent_path", method: "POST", rejection: true, path: func(s *session) string { return "/api/workspaces/" + s.id("ws") + "/operations" }, body: bodyOf(`{"source":"cat ../outside.txt"}`), check: rejectOperation},
		{name: "reject_reserved_journal", method: "POST", rejection: true, path: func(s *session) string { return "/api/workspaces/" + s.id("ws") + "/operations" }, body: bodyOf(`{"source":"cat .reassay/events.jsonl"}`), check: rejectOperation},
		{name: "reject_hook_path", method: "POST", rejection: true, path: func(s *session) string { return "/api/workspaces/" + s.id("ws") + "/operations" }, body: bodyOf(`{"source":"write .git/hooks/pre-commit --text \"x\""}`), check: rejectOperation},
		{name: "rollback_failed_stage", method: "POST", diffStatus: true, path: func(s *session) string { return "/api/workspaces/" + s.id("ws") + "/operations" }, body: bodyOf(`{"source":"write rollback.txt --text \"hello\"\ncat absent.txt"}`), check: func(t *testing.T, s *session, res response) {
			if res.status < 400 {
				status, ok := field(res, "status")
				if !ok || (status != "rolled_back" && status != "failed" && status != "unresolved") {
					t.Errorf("failed stage must be reported as failed, got status %d body %s", res.status, trimBody(res.body))
				}
			}
			path := filepath.Join(s.impl.root, "rollback.txt")
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Errorf("stage-1 write was not rolled back: stat err=%v", err)
			}
		}},
		{name: "external_change_blocks_undo", method: "POST", path: func(s *session) string { return "/api/workspaces/" + s.id("ws") + "/operations" }, body: bodyOf(`{"source":"write external.txt --text \"original\""}`), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			capture(t, s, res, "op", "id")
		}},
		{name: "modify_after_commit", method: "GET", path: literalPath("/api/health"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			writeFile(t, filepath.Join(s.impl.root, "external.txt"), "ORIGINAL")
		}},
		{name: "undo_conflict", method: "POST", path: opPath("op", "/undo"), body: bodyOf("{}"), wantStatus: 409, check: func(t *testing.T, s *session, res response) {
			content := readFile(filepath.Join(s.impl.root, "external.txt"))
			if content != "ORIGINAL" {
				t.Errorf("undo must not overwrite an externally modified file, got %q", content)
			}
		}},
	}
	runScenario(t, "workspace_safety", rawA, rawB, steps)
}

func rejectOperation(t *testing.T, s *session, res response) {
	t.Helper()
	if res.status < 400 || res.status > 499 {
		t.Errorf("%s: unsafe operation was accepted with status %d: %s", s.impl.label, res.status, trimBody(res.body))
		return
	}
	code, ok := errorCode(res)
	if !ok {
		t.Errorf("%s: unsafe operation returned no error envelope: %s", s.impl.label, trimBody(res.body))
		return
	}
	if code != "invalid_command" && code != "path_unsafe" && code != "invalid_input" && code != "forbidden" && code != "not_found" {
		t.Errorf("%s: unsafe operation error code %q is unexpected", s.impl.label, code)
	}
}
