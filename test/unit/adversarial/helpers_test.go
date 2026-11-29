package adversarial

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	apiB "reassay/internal/alt/user/api"
	apiA "reassay/internal/user/api"
)

const adversarialToken = "adversarial-local-token-0123456789"

type backend struct {
	name     string
	root     string
	token    string
	handler  http.Handler
	close    func() error
	expected func(uint64) uint64
}

type response struct {
	status int
	body   []byte
	header http.Header
}

type errorEnvelope struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type session struct {
	ID      string `json:"id"`
	NextSeq uint64 `json:"next_seq"`
	State   string `json:"state"`
}

type event struct {
	ID        string          `json:"id"`
	SessionID string          `json:"session_id"`
	Seq       uint64          `json:"seq"`
	Kind      string          `json:"kind"`
	Payload   json.RawMessage `json:"payload"`
}

type eventView struct {
	Session   session `json:"session"`
	Events    []event `json:"events"`
	NextAfter uint64  `json:"next_after"`
}

type operation struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	Sequence    uint64 `json:"sequence"`
	Status      string `json:"status"`
	UndoOf      string `json:"undo_of"`
	UndoneBy    string `json:"undone_by"`
	Failure     *struct {
		Code string `json:"code"`
	} `json:"failure"`
	Decision struct {
		Outcome    string `json:"outcome"`
		ReasonCode string `json:"reason_code"`
	} `json:"decision"`
	Stages []struct {
		Atoms []struct {
			ID      string `json:"id"`
			Status  string `json:"status"`
			Inverse any    `json:"inverse"`
		} `json:"atoms"`
	} `json:"stages"`
}

type projectView struct {
	ID           string   `json:"id"`
	WorkspaceIDs []string `json:"workspace_ids"`
	Members      []struct {
		WorkspaceID string `json:"workspace_id"`
		Available   bool   `json:"available"`
	} `json:"members"`
}

type turn struct {
	ID       string `json:"id"`
	Status   string `json:"status"`
	Boundary uint64 `json:"boundary_seq"`
	Request  string `json:"request_hash"`
	Failure  *struct {
		Outcome string `json:"outcome"`
		Code    string `json:"code"`
	} `json:"failure"`
}

func newBackend(t testing.TB, name string) *backend {
	t.Helper()
	t.Setenv("REASSAY_OTLP_ENDPOINT", "")
	t.Setenv("REASSAY_OTLP_AUTHORIZATION", "")
	root := t.TempDir()
	if name == "A" {
		server, err := apiA.New(apiA.Options{Root: root, Token: adversarialToken, Version: "adversarial", TurnRunDeadline: 2 * time.Second})
		if err != nil {
			t.Fatalf("new A: %v", err)
		}
		t.Cleanup(func() {
			if err := server.Close(); err != nil {
				t.Errorf("close A: %v", err)
			}
		})
		return &backend{name: name, root: root, token: adversarialToken, handler: server.Handler(), close: server.Close, expected: func(next uint64) uint64 {
			if next == 0 {
				return 0
			}
			return next - 1
		}}
	}
	server, err := apiB.New(apiB.Options{Root: root, Token: adversarialToken, Version: "adversarial", TurnRunDeadline: 2 * time.Second})
	if err != nil {
		t.Fatalf("new B: %v", err)
	}
	t.Cleanup(func() {
		if err := server.Close(); err != nil {
			t.Errorf("close B: %v", err)
		}
	})
	return &backend{name: name, root: root, token: adversarialToken, handler: server.Handler(), close: server.Close, expected: func(next uint64) uint64 {
		if next == 0 {
			return 0
		}
		return next - 1
	}}
}

func (b *backend) do(t testing.TB, method, target string, body []byte, headers map[string]string, host string) response {
	t.Helper()
	request := httptest.NewRequest(method, target, bytes.NewReader(body))
	request.Host = host
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	recorder := httptest.NewRecorder()
	b.handler.ServeHTTP(recorder, request)
	return response{status: recorder.Code, body: recorder.Body.Bytes(), header: recorder.Header()}
}

func (b *backend) call(t testing.TB, method, target string, body []byte, headers map[string]string) response {
	t.Helper()
	return b.do(t, method, target, body, headers, "127.0.0.1")
}

func (b *backend) api(t testing.TB, method, target string, body []byte) response {
	t.Helper()
	return b.call(t, method, target, body, map[string]string{"Authorization": "Bearer " + b.token})
}

func marshal(t testing.TB, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return data
}

func decode(t testing.TB, value response, target any) {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(value.body))
	if err := decoder.Decode(target); err != nil {
		t.Fatalf("decode %s %d: %v: %s", target, value.status, err, value.body)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		t.Fatalf("trailing response JSON: %v", err)
	}
}

func requireStatus(t testing.TB, value response, status int) {
	t.Helper()
	if value.status != status {
		t.Fatalf("status %d want %d: %s", value.status, status, value.body)
	}
}

func requireError(t testing.TB, b *backend, value response, status int, code string) {
	t.Helper()
	if value.status != status {
		t.Fatalf("%s status %d want %d: %s", b.name, value.status, status, value.body)
	}
	var envelope errorEnvelope
	decode(t, value, &envelope)
	if envelope.Error.Code == "" || envelope.Error.Message == "" || code != "" && envelope.Error.Code != code {
		t.Fatalf("%s error = %#v want code %q", b.name, envelope.Error, code)
	}
	assertSafeError(t, b, value)
}

func assertSafeError(t testing.TB, b *backend, value response) {
	t.Helper()
	if value.status < 400 || value.status >= 500 {
		t.Fatalf("%s expected 4xx got %d: %s", b.name, value.status, value.body)
	}
	body := string(value.body)
	if strings.Contains(body, b.token) || strings.Contains(body, b.root) || strings.Contains(body, ".reassay/") || strings.Contains(body, `:\`) || strings.Contains(body, "/Users/") || strings.Contains(body, "/home/") || strings.Contains(body, "/tmp/") {
		t.Fatalf("%s leaked sensitive data: %s", b.name, value.body)
	}
	var envelope errorEnvelope
	decode(t, value, &envelope)
	if envelope.Error.Code == "" || envelope.Error.Message == "" || envelope.Error.Code == "internal" {
		t.Fatalf("%s unsafe error envelope: %s", b.name, value.body)
	}
}

func journalSnapshot(t testing.TB, b *backend) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(b.root, ".reassay", "events.jsonl"))
	if err != nil {
		t.Fatalf("read journal: %v", err)
	}
	digest := sha256.Sum256(data)
	return fmt.Sprintf("%d:%s", len(data), hex.EncodeToString(digest[:]))
}

func requireJournalUnchanged(t testing.TB, b *backend, before string) {
	t.Helper()
	if after := journalSnapshot(t, b); after != before {
		t.Fatalf("%s journal changed after rejected request", b.name)
	}
}

func treeSnapshot(t testing.TB, root string) string {
	t.Helper()
	var output strings.Builder
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		output.WriteString(filepath.ToSlash(relative))
		output.WriteByte(':')
		info, err := entry.Info()
		if err != nil {
			return err
		}
		output.WriteString(info.Mode().String())
		output.WriteByte(':')
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			digest := sha256.Sum256(data)
			output.WriteString(hex.EncodeToString(digest[:]))
		}
		output.WriteByte('\n')
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot tree: %v", err)
	}
	return output.String()
}

func listIDs(t testing.TB, b *backend, target string) []string {
	t.Helper()
	value := b.api(t, http.MethodGet, target, nil)
	requireStatus(t, value, http.StatusOK)
	var result struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	decode(t, value, &result)
	ids := make([]string, 0, len(result.Items))
	for _, item := range result.Items {
		ids = append(ids, item.ID)
	}
	return ids
}

func createWorkspace(t testing.TB, b *backend, root string) string {
	t.Helper()
	value := b.api(t, http.MethodPost, "/api/workspaces", marshal(t, map[string]string{"name": "workspace", "root": root}))
	requireStatus(t, value, http.StatusCreated)
	var result struct {
		ID   string `json:"id"`
		Root string `json:"root"`
	}
	decode(t, value, &result)
	if result.ID == "" || result.Root == "" {
		t.Fatalf("%s returned invalid workspace", b.name)
	}
	return result.ID
}

func createProject(t testing.TB, b *backend) string {
	t.Helper()
	value := b.api(t, http.MethodPost, "/api/projects", marshal(t, map[string]string{"name": "project", "description": "adversarial"}))
	requireStatus(t, value, http.StatusCreated)
	var result struct {
		ID string `json:"id"`
	}
	decode(t, value, &result)
	return result.ID
}

func createConfiguration(t testing.TB, b *backend) string {
	t.Helper()
	body := []byte(`{"name":"mock","revision":{"provider":{"provider":"mock"},"tools":{"allow_workspace_tools":false,"max_tool_rounds":0}}}`)
	value := b.api(t, http.MethodPost, "/api/configurations", body)
	requireStatus(t, value, http.StatusCreated)
	var result struct {
		ID string `json:"id"`
	}
	decode(t, value, &result)
	return result.ID
}

func createSession(t testing.TB, b *backend) session {
	t.Helper()
	value := b.api(t, http.MethodPost, "/api/sessions", []byte(`{"title":"adversarial session"}`))
	requireStatus(t, value, http.StatusCreated)
	var result session
	decode(t, value, &result)
	return result
}

func getSession(t testing.TB, b *backend, id string) session {
	t.Helper()
	value := b.api(t, http.MethodGet, "/api/sessions/"+id, nil)
	requireStatus(t, value, http.StatusOK)
	var result session
	decode(t, value, &result)
	return result
}

func readEvents(t testing.TB, b *backend, id string) eventView {
	t.Helper()
	value := b.api(t, http.MethodGet, "/api/sessions/"+id+"/events?limit=1000", nil)
	requireStatus(t, value, http.StatusOK)
	var result eventView
	decode(t, value, &result)
	return result
}

func appendNote(t testing.TB, b *backend, current session, content string) session {
	t.Helper()
	body := marshal(t, map[string]any{"expected_seq": b.expected(current.NextSeq), "kind": "note", "content": content})
	value := b.api(t, http.MethodPost, "/api/sessions/"+current.ID+"/append", body)
	requireStatus(t, value, http.StatusOK)
	var result event
	decode(t, value, &result)
	if result.Seq == 0 {
		t.Fatal("append returned zero sequence")
	}
	return getSession(t, b, current.ID)
}

func executeOperation(t testing.TB, b *backend, workspaceID, source string) operation {
	t.Helper()
	value := b.api(t, http.MethodPost, "/api/workspaces/"+workspaceID+"/operations", marshal(t, map[string]string{"source": source}))
	requireStatus(t, value, http.StatusOK)
	var result operation
	decode(t, value, &result)
	if result.ID == "" || result.Status != "succeeded" {
		t.Fatalf("%s operation did not succeed: %#v", b.name, result)
	}
	return result
}
