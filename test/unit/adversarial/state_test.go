package adversarial

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestSessionWireSequenceContract(t *testing.T) {
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			b := newBackend(t, name)
			current := createSession(t, b)
			view := readEvents(t, b, current.ID)
			if len(view.Events) == 0 {
				t.Fatal("new session has no creation event")
			}
			last := view.Events[len(view.Events)-1].Seq
			if current.NextSeq != last+1 {
				t.Fatalf("next_seq=%d last_event=%d; web client requires next sequence", current.NextSeq, last)
			}
			body := marshal(t, map[string]any{"expected_seq": current.NextSeq - 1, "kind": "note", "content": "web sequence"})
			value := b.api(t, http.MethodPost, "/api/sessions/"+current.ID+"/append", body)
			requireStatus(t, value, http.StatusOK)
		})
	}
}

func sendPayload(t testing.TB, b *backend, current session, configurationID, key, content string) []byte {
	t.Helper()
	return marshal(t, map[string]any{
		"expected_seq":           b.expected(current.NextSeq),
		"idempotency_key":        key,
		"configuration_id":       configurationID,
		"configuration_revision": 1,
		"content":                content,
	})
}

func TestSessionStaleIdempotencyAndArchive(t *testing.T) {
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			b := newBackend(t, name)
			configurationID := createConfiguration(t, b)
			current := createSession(t, b)
			expected := b.expected(current.NextSeq)
			stale := expected
			if stale > 0 {
				stale--
			} else {
				stale = 1
			}
			before := journalSnapshot(t, b)
			value := b.api(t, http.MethodPost, "/api/sessions/"+current.ID+"/append", marshal(t, map[string]any{"expected_seq": stale, "kind": "note", "content": "stale"}))
			requireError(t, b, value, http.StatusConflict, "stale")
			requireJournalUnchanged(t, b, before)

			firstExpected := b.expected(current.NextSeq)
			current = appendNote(t, b, current, "first note")
			expected = b.expected(current.NextSeq)
			before = journalSnapshot(t, b)
			value = b.api(t, http.MethodPost, "/api/sessions/"+current.ID+"/append", marshal(t, map[string]any{"expected_seq": firstExpected, "kind": "note", "content": "duplicate"}))
			requireError(t, b, value, http.StatusConflict, "stale")
			requireJournalUnchanged(t, b, before)

			before = journalSnapshot(t, b)
			value = b.api(t, http.MethodPost, "/api/sessions/"+current.ID+"/append", marshal(t, map[string]any{"expected_seq": expected, "kind": "turn.started", "content": "forged"}))
			requireError(t, b, value, http.StatusBadRequest, "invalid_input")
			requireJournalUnchanged(t, b, before)

			expected = b.expected(current.NextSeq)
			stale = expected
			if stale > 0 {
				stale--
			} else {
				stale = 1
			}
			before = journalSnapshot(t, b)
			value = b.api(t, http.MethodPost, "/api/sessions/"+current.ID+"/send", marshal(t, map[string]any{"expected_seq": stale, "idempotency_key": "stale-send", "configuration_id": configurationID, "configuration_revision": 1, "content": "stale"}))
			requireError(t, b, value, http.StatusConflict, "stale")
			requireJournalUnchanged(t, b, before)

			originalPayload := sendPayload(t, b, current, configurationID, "same-key", "hello")
			value = b.api(t, http.MethodPost, "/api/sessions/"+current.ID+"/send", originalPayload)
			requireStatus(t, value, http.StatusOK)
			var firstTurn turn
			decode(t, value, &firstTurn)
			if firstTurn.ID == "" || firstTurn.Status != "responded" {
				t.Fatalf("unexpected turn: %#v", firstTurn)
			}
			current = getSession(t, b, current.ID)
			before = journalSnapshot(t, b)
			value = b.api(t, http.MethodPost, "/api/sessions/"+current.ID+"/send", originalPayload)
			requireStatus(t, value, http.StatusOK)
			var cachedTurn turn
			decode(t, value, &cachedTurn)
			if cachedTurn.ID != firstTurn.ID || cachedTurn.Request != firstTurn.Request {
				t.Fatalf("idempotent retry did not return cached turn: %#v %#v", firstTurn, cachedTurn)
			}
			requireJournalUnchanged(t, b, before)

			before = journalSnapshot(t, b)
			value = b.api(t, http.MethodPost, "/api/sessions/"+current.ID+"/send", sendPayload(t, b, current, configurationID, "same-key", "different"))
			requireError(t, b, value, http.StatusConflict, "conflict")
			requireJournalUnchanged(t, b, before)

			value = b.api(t, http.MethodPost, "/api/sessions/"+current.ID+"/archive", nil)
			requireStatus(t, value, http.StatusOK)
			current = getSession(t, b, current.ID)
			if current.State != "archived" {
				t.Fatalf("archive state = %q", current.State)
			}
			before = journalSnapshot(t, b)
			value = b.api(t, http.MethodPost, "/api/sessions/"+current.ID+"/append", marshal(t, map[string]any{"expected_seq": b.expected(current.NextSeq), "kind": "note", "content": "after archive"}))
			requireError(t, b, value, http.StatusConflict, "archived")
			requireJournalUnchanged(t, b, before)

			before = journalSnapshot(t, b)
			value = b.api(t, http.MethodPost, "/api/sessions/"+current.ID+"/send", sendPayload(t, b, current, configurationID, "new-key", "after archive"))
			requireError(t, b, value, http.StatusConflict, "archived")
			requireJournalUnchanged(t, b, before)

			before = journalSnapshot(t, b)
			value = b.api(t, http.MethodPost, "/api/sessions/"+current.ID+"/send", originalPayload)
			requireError(t, b, value, http.StatusConflict, "archived")
			requireJournalUnchanged(t, b, before)

			before = journalSnapshot(t, b)
			read := b.api(t, http.MethodGet, "/api/sessions/"+current.ID+"/events?limit=1000", nil)
			requireStatus(t, read, http.StatusOK)
			grep := b.api(t, http.MethodGet, "/api/sessions/"+current.ID+"/grep?q=note&limit=100", nil)
			requireStatus(t, grep, http.StatusOK)
			requireJournalUnchanged(t, b, before)
		})
	}
}

func TestOperationUndoEligibilityAndConflicts(t *testing.T) {
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			b := newBackend(t, name)
			root := t.TempDir()
			path := filepath.Join(root, "victim")
			if err := os.WriteFile(path, []byte("seed"), 0o600); err != nil {
				t.Fatal(err)
			}
			workspaceID := createWorkspace(t, b, root)
			first := executeOperation(t, b, workspaceID, "write victim --text one")
			value := b.api(t, http.MethodGet, "/api/operations/"+first.ID+"/eligibility", nil)
			requireStatus(t, value, http.StatusOK)
			var eligibility struct {
				Eligible bool   `json:"eligible"`
				Reason   string `json:"reason"`
			}
			decode(t, value, &eligibility)
			if !eligibility.Eligible || eligibility.Reason == "" {
				t.Fatalf("latest operation not eligible: %#v", eligibility)
			}

			second := executeOperation(t, b, workspaceID, "write victim --text two")
			value = b.api(t, http.MethodGet, "/api/operations/"+first.ID+"/eligibility", nil)
			requireStatus(t, value, http.StatusOK)
			decode(t, value, &eligibility)
			if eligibility.Eligible || eligibility.Reason == "" {
				t.Fatalf("non-latest operation eligible: %#v", eligibility)
			}
			before := journalSnapshot(t, b)
			value = b.api(t, http.MethodPost, "/api/operations/"+first.ID+"/undo", nil)
			requireError(t, b, value, http.StatusConflict, "conflict")
			requireJournalUnchanged(t, b, before)
			data, err := os.ReadFile(path)
			if err != nil || string(data) != "two" {
				t.Fatalf("non-latest undo changed file: %q %v", data, err)
			}

			if err := os.WriteFile(path, []byte("external"), 0o600); err != nil {
				t.Fatal(err)
			}
			before = journalSnapshot(t, b)
			value = b.api(t, http.MethodPost, "/api/operations/"+second.ID+"/undo", nil)
			requireError(t, b, value, http.StatusConflict, "conflict")
			requireJournalUnchanged(t, b, before)
			data, err = os.ReadFile(path)
			if err != nil || string(data) != "external" {
				t.Fatalf("conflicted undo changed file: %q %v", data, err)
			}

			if err := os.WriteFile(path, []byte("two"), 0o600); err != nil {
				t.Fatal(err)
			}
			value = b.api(t, http.MethodPost, "/api/operations/"+second.ID+"/undo", nil)
			requireStatus(t, value, http.StatusOK)
			var undo operation
			decode(t, value, &undo)
			if undo.UndoOf != second.ID || undo.Status != "succeeded" {
				t.Fatalf("invalid undo operation: %#v", undo)
			}
			data, err = os.ReadFile(path)
			if err != nil || string(data) != "one" {
				t.Fatalf("undo did not restore prior state: %q %v", data, err)
			}
			value = b.api(t, http.MethodGet, "/api/operations/"+undo.ID+"/eligibility", nil)
			requireStatus(t, value, http.StatusOK)
			decode(t, value, &eligibility)
			if eligibility.Eligible || eligibility.Reason == "" {
				t.Fatalf("undo operation eligible for undo: %#v", eligibility)
			}
		})
	}
}

func TestCursorManipulation(t *testing.T) {
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			b := newBackend(t, name)
			root := t.TempDir()
			workspaceID := createWorkspace(t, b, root)
			current := createSession(t, b)
			invalid := []string{"-1", "18446744073709551616", "nope", "+1", "1 ", "1&after=2"}
			for _, cursor := range invalid {
				t.Run("operations_"+cursor, func(t *testing.T) {
					before := journalSnapshot(t, b)
					value := b.api(t, http.MethodGet, "/api/workspaces/"+workspaceID+"/operations?after="+url.QueryEscape(cursor), nil)
					if value.status < 400 || value.status >= 500 {
						t.Fatalf("invalid cursor accepted: %d %s", value.status, value.body)
					}
					assertSafeError(t, b, value)
					requireJournalUnchanged(t, b, before)
				})
				t.Run("events_"+cursor, func(t *testing.T) {
					before := journalSnapshot(t, b)
					value := b.api(t, http.MethodGet, "/api/sessions/"+current.ID+"/events?after="+url.QueryEscape(cursor), nil)
					if value.status < 400 || value.status >= 500 {
						t.Fatalf("invalid cursor accepted: %d %s", value.status, value.body)
					}
					assertSafeError(t, b, value)
					requireJournalUnchanged(t, b, before)
				})
			}
			before := journalSnapshot(t, b)
			value := b.api(t, http.MethodGet, "/api/workspaces/"+workspaceID+"/operations?after=1&after=2", nil)
			if value.status < 400 || value.status >= 500 {
				t.Fatalf("duplicate operation cursor accepted: %d %s", value.status, value.body)
			}
			assertSafeError(t, b, value)
			requireJournalUnchanged(t, b, before)
			value = b.api(t, http.MethodGet, "/api/sessions/"+current.ID+"/events?after=1&after=2", nil)
			if value.status < 400 || value.status >= 500 {
				t.Fatalf("duplicate event cursor accepted: %d %s", value.status, value.body)
			}
			assertSafeError(t, b, value)
			requireJournalUnchanged(t, b, before)
			value = b.api(t, http.MethodGet, "/api/workspaces/"+workspaceID+"/operations?after=18446744073709551615", nil)
			requireStatus(t, value, http.StatusOK)
			value = b.api(t, http.MethodGet, "/api/sessions/"+current.ID+"/events?after=18446744073709551615", nil)
			requireStatus(t, value, http.StatusOK)
		})
	}
}

func TestProjectMembershipPositionAndDuplicates(t *testing.T) {
	maximum := int(^uint(0) >> 1)
	invalid := []string{strconv.Itoa(-1), strconv.Itoa(maximum), "9223372036854775808"}
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			for _, position := range invalid {
				t.Run(position, func(t *testing.T) {
					b := newBackend(t, name)
					root := t.TempDir()
					workspaceID := createWorkspace(t, b, root)
					projectID := createProject(t, b)
					before := journalSnapshot(t, b)
					body := []byte(fmt.Sprintf(`{"workspace_id":%q,"position":%s}`, workspaceID, position))
					value := b.api(t, http.MethodPost, "/api/projects/"+projectID+"/members", body)
					if value.status < 400 || value.status >= 500 {
						t.Fatalf("invalid position accepted: %d %s", value.status, value.body)
					}
					assertSafeError(t, b, value)
					requireJournalUnchanged(t, b, before)
					view := b.api(t, http.MethodGet, "/api/projects/"+projectID, nil)
					requireStatus(t, view, http.StatusOK)
					var project projectView
					decode(t, view, &project)
					if len(project.WorkspaceIDs) != 0 {
						t.Fatal("rejected membership changed project")
					}
				})
			}
			t.Run("ordering_and_duplicate", func(t *testing.T) {
				b := newBackend(t, name)
				var workspaces []string
				for index := 0; index < 3; index++ {
					workspaces = append(workspaces, createWorkspace(t, b, t.TempDir()))
				}
				projectID := createProject(t, b)
				for index, position := range []int{0, 0, 1} {
					body := marshal(t, map[string]any{"workspace_id": workspaces[index], "position": position})
					value := b.api(t, http.MethodPost, "/api/projects/"+projectID+"/members", body)
					requireStatus(t, value, http.StatusOK)
				}
				value := b.api(t, http.MethodGet, "/api/projects/"+projectID, nil)
				requireStatus(t, value, http.StatusOK)
				var project projectView
				decode(t, value, &project)
				want := []string{workspaces[1], workspaces[2], workspaces[0]}
				if strings.Join(project.WorkspaceIDs, ",") != strings.Join(want, ",") {
					t.Fatalf("membership order %v want %v", project.WorkspaceIDs, want)
				}
				before := journalSnapshot(t, b)
				body := marshal(t, map[string]any{"workspace_id": workspaces[1], "position": 0})
				value = b.api(t, http.MethodPost, "/api/projects/"+projectID+"/members", body)
				requireError(t, b, value, http.StatusConflict, "conflict")
				requireJournalUnchanged(t, b, before)
			})
		})
	}
}

func TestSessionGrepPathologicalAndUnicode(t *testing.T) {
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			b := newBackend(t, name)
			current := createSession(t, b)
			current = appendNote(t, b, current, strings.Repeat("a", 10000))
			current = appendNote(t, b, current, "Ωμέγα needle 🙂 literal (?=x) (a+)+$ <script>alert(1)</script>")
			current = appendNote(t, b, current, "İSTANBUL Σς e\u0301")
			queries := []string{strings.Repeat("a", 256), "(?=x)", "(a+)+$", "ΩΜΈΓΑ", "🙂", "istanbul", "Σ", "<script>", string([]byte{0xff})}
			for _, query := range queries {
				t.Run(strconv.Quote(query), func(t *testing.T) {
					before := journalSnapshot(t, b)
					start := time.Now()
					value := b.api(t, http.MethodGet, "/api/sessions/"+current.ID+"/grep?q="+url.QueryEscape(query)+"&limit=100", nil)
					if elapsed := time.Since(start); elapsed > 2*time.Second {
						t.Fatalf("grep took %s", elapsed)
					}
					requireStatus(t, value, http.StatusOK)
					var result struct {
						Items []struct {
							Event   event  `json:"event"`
							Excerpt string `json:"excerpt"`
						} `json:"items"`
					}
					decode(t, value, &result)
					for _, match := range result.Items {
						if match.Event.Seq == 0 || !utf8.ValidString(match.Excerpt) || utf8.RuneCountInString(match.Excerpt) > 166 {
							t.Fatalf("invalid grep excerpt %q", match.Excerpt)
						}
					}
					if strings.Contains(string(value.body), "<script>") || strings.Contains(string(value.body), b.root) || strings.Contains(string(value.body), adversarialToken) {
						t.Fatal("grep leaked or rendered untrusted text")
					}
					requireJournalUnchanged(t, b, before)
				})
			}
			for _, query := range []string{"", strings.Repeat("a", 257)} {
				value := b.api(t, http.MethodGet, "/api/sessions/"+current.ID+"/grep?q="+url.QueryEscape(query), nil)
				requireError(t, b, value, http.StatusBadRequest, "invalid_input")
			}
		})
	}
}
