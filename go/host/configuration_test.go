package host

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reassay/configuration"
)

func configurationRequest(t *testing.T, handler http.Handler, method, target, body string, guarded bool) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if guarded {
		req.Header.Set("X-Reassay", "1")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func createConfiguration(t *testing.T, server *Server, body string) configurationResponse {
	t.Helper()
	rec := configurationRequest(t, server.Handler(), http.MethodPost, "/api/configurations", body, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/configurations status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	var created configurationResponse
	decodeJSON(t, rec, &created)
	return created
}

func publishConfiguration(t *testing.T, server *Server, id string, body string) configurationResponse {
	t.Helper()
	rec := configurationRequest(t, server.Handler(), http.MethodPost, "/api/configurations/"+id+"/revisions", body, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST revisions status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	var published configurationResponse
	decodeJSON(t, rec, &published)
	return published
}

func fullConfigurationBody() string {
	return `{"name":"Alpha","provider":"openai","model":"gpt-x","persona":"architect",` +
		`"instructions":["instruction_a","instruction_b"],` +
		`"components":[{"kind":"mcp","id":"mcp_a","version":"1.2.3"},{"kind":"skill","id":"skill_a","version":"2"}],` +
		`"budget":{"contextTokens":32000,"maxSteps":8,"concurrency":3},` +
		`"params":{"temperature":0.7,"maxOutput":2048,"thinking":"medium"}}`
}

func TestConfigurationsLifecycle(t *testing.T) {
	server, _ := newTestServer(t)
	created := createConfiguration(t, server, fullConfigurationBody())

	if !strings.HasPrefix(created.Configuration.ID, "configuration_") {
		t.Fatalf("id = %q", created.Configuration.ID)
	}
	if created.Configuration.Name != "Alpha" || created.Configuration.LatestRevision != 1 {
		t.Fatalf("configuration = %+v", created.Configuration)
	}
	if created.Configuration.CreatedAt == 0 || created.Configuration.UpdatedAt != created.Configuration.CreatedAt {
		t.Fatalf("timestamps = %+v", created.Configuration)
	}
	wantRevision := configuration.Revision{
		Revision:  1,
		CreatedAt: created.Revision.CreatedAt,
		Provider:  "openai",
		Model:     "gpt-x",
		Persona:   "architect",
		Instructions: []string{
			"instruction_a", "instruction_b",
		},
		Components: []configuration.Component{
			{Kind: "mcp", ID: "mcp_a", Version: "1.2.3"},
			{Kind: "skill", ID: "skill_a", Version: "2"},
		},
		Budget: configuration.Budget{ContextTokens: 32000, MaxSteps: 8, Concurrency: 3},
		Params: configuration.Params{Temperature: 0.7, MaxOutput: 2048, Thinking: "medium"},
	}
	if created.Revision.CreatedAt != created.Configuration.CreatedAt {
		t.Fatalf("revision createdAt = %d, configuration createdAt = %d",
			created.Revision.CreatedAt, created.Configuration.CreatedAt)
	}
	if fmt.Sprintf("%#v", created.Revision) != fmt.Sprintf("%#v", wantRevision) {
		t.Fatalf("revision = %#v, want %#v", created.Revision, wantRevision)
	}

	rec := get(t, server.Handler(), "/api/configurations")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET list status = %d: %s", rec.Code, rec.Body.String())
	}
	var list configurationsListResponse
	decodeJSON(t, rec, &list)
	if len(list.Configurations) != 1 || list.Configurations[0].ID != created.Configuration.ID {
		t.Fatalf("list = %+v", list.Configurations)
	}

	rec = get(t, server.Handler(), "/api/configurations/"+created.Configuration.ID)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET configuration status = %d: %s", rec.Code, rec.Body.String())
	}
	var fetched configurationResponse
	decodeJSON(t, rec, &fetched)
	if fetched.Configuration.ID != created.Configuration.ID || fetched.Revision.Revision != 1 {
		t.Fatalf("GET configuration = %+v", fetched)
	}

	publishBody := `{"expectedRevision":1,"name":"Alpha v2","provider":"anthropic","model":"claude-x",` +
		`"persona":"reviewer","instructions":["instruction_c"],` +
		`"components":[{"kind":"tool","id":"tool_a","version":"3"}],` +
		`"budget":{"contextTokens":64000,"maxSteps":16,"concurrency":4},` +
		`"params":{"temperature":1.2,"maxOutput":4096,"thinking":"high"}}`
	published := publishConfiguration(t, server, created.Configuration.ID, publishBody)
	if published.Configuration.Name != "Alpha v2" || published.Configuration.LatestRevision != 2 {
		t.Fatalf("published configuration = %+v", published.Configuration)
	}
	if published.Revision.Revision != 2 || published.Revision.Model != "claude-x" ||
		published.Revision.Params.Thinking != "high" {
		t.Fatalf("published revision = %+v", published.Revision)
	}
	if published.Configuration.CreatedAt != created.Configuration.CreatedAt {
		t.Fatalf("createdAt changed: %d then %d", created.Configuration.CreatedAt, published.Configuration.CreatedAt)
	}

	rec = get(t, server.Handler(), "/api/configurations/"+created.Configuration.ID)
	var latest configurationResponse
	decodeJSON(t, rec, &latest)
	if latest.Configuration.LatestRevision != 2 || latest.Revision.Revision != 2 || latest.Configuration.Name != "Alpha v2" {
		t.Fatalf("GET latest = %+v", latest)
	}

	rec = get(t, server.Handler(), "/api/configurations/"+created.Configuration.ID+"/revisions")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET history status = %d: %s", rec.Code, rec.Body.String())
	}
	var history configurationRevisionsResponse
	decodeJSON(t, rec, &history)
	if len(history.Revisions) != 2 ||
		history.Revisions[0].Revision != 2 || history.Revisions[1].Revision != 1 {
		t.Fatalf("history = %+v", history.Revisions)
	}
	if history.Revisions[0].CreatedAt != published.Revision.CreatedAt ||
		history.Revisions[1].CreatedAt != created.Revision.CreatedAt {
		t.Fatalf("history timestamps = %+v", history.Revisions)
	}

	rec = get(t, server.Handler(), "/api/configurations/"+created.Configuration.ID+"/revisions/1")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET revision 1 status = %d: %s", rec.Code, rec.Body.String())
	}
	var old configurationResponse
	decodeJSON(t, rec, &old)
	if old.Configuration.Name != "Alpha v2" || old.Revision.Revision != 1 ||
		old.Revision.Model != "gpt-x" || len(old.Revision.Instructions) != 2 {
		t.Fatalf("old revision = %+v", old)
	}
	if old.Revision.CreatedAt != created.Revision.CreatedAt {
		t.Fatalf("old revision createdAt = %d, want %d", old.Revision.CreatedAt, created.Revision.CreatedAt)
	}

	rec = get(t, server.Handler(), "/api/configurations/"+created.Configuration.ID+"/revisions/2")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET revision 2 status = %d: %s", rec.Code, rec.Body.String())
	}
	var current configurationResponse
	decodeJSON(t, rec, &current)
	if current.Revision.Revision != 2 || current.Revision.Provider != "anthropic" {
		t.Fatalf("current revision = %+v", current.Revision)
	}
}

func TestConfigurationsStaleRevision(t *testing.T) {
	server, _ := newTestServer(t)
	created := createConfiguration(t, server, fullConfigurationBody())
	_ = publishConfiguration(t, server, created.Configuration.ID, `{"expectedRevision":1,"name":"Second",`+
		`"provider":"p","model":"m","persona":"","instructions":[],"components":[],`+
		`"budget":{"contextTokens":1,"maxSteps":1,"concurrency":1},`+
		`"params":{"temperature":0,"maxOutput":0,"thinking":""}}`)

	rec := configurationRequest(t, server.Handler(), http.MethodPost,
		"/api/configurations/"+created.Configuration.ID+"/revisions",
		`{"expectedRevision":1,"name":"Stale","provider":"p","model":"m","instructions":[],"components":[],`+
			`"budget":{"contextTokens":1,"maxSteps":1,"concurrency":1},"params":{"temperature":0,"maxOutput":0,"thinking":""}}`,
		true)
	if rec.Code != http.StatusConflict {
		t.Fatalf("stale POST status = %d, want 409: %s", rec.Code, rec.Body.String())
	}
	var failure map[string]string
	decodeJSON(t, rec, &failure)
	if failure["error"] == "" {
		t.Fatalf("stale response body = %s", rec.Body.String())
	}

	rec = get(t, server.Handler(), "/api/configurations/"+created.Configuration.ID)
	var current configurationResponse
	decodeJSON(t, rec, &current)
	if current.Configuration.LatestRevision != 2 || current.Configuration.Name != "Second" {
		t.Fatalf("state after stale publish = %+v", current)
	}
	if strings.Contains(rec.Body.String(), "configurations.json") {
		t.Fatalf("response leaked a filesystem path: %s", rec.Body.String())
	}
}

func TestConfigurationsNotFound(t *testing.T) {
	server, _ := newTestServer(t)
	created := createConfiguration(t, server, fullConfigurationBody())

	targets := []string{
		"/api/configurations/configuration_missing",
		"/api/configurations/configuration_missing/revisions",
		"/api/configurations/configuration_missing/revisions/1",
		"/api/configurations/" + created.Configuration.ID + "/revisions/0",
		"/api/configurations/" + created.Configuration.ID + "/revisions/99",
	}
	for _, target := range targets {
		rec := get(t, server.Handler(), target)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want 404: %s", target, rec.Code, rec.Body.String())
		}
		var failure map[string]string
		decodeJSON(t, rec, &failure)
		if failure["error"] == "" {
			t.Errorf("GET %s body = %s", target, rec.Body.String())
		}
	}

	rec := configurationRequest(t, server.Handler(), http.MethodPost,
		"/api/configurations/configuration_missing/revisions",
		`{"expectedRevision":1,"name":"Missing","provider":"","model":"","instructions":[],"components":[],`+
			`"budget":{"contextTokens":0,"maxSteps":0,"concurrency":0},"params":{"temperature":0,"maxOutput":0,"thinking":""}}`,
		true)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("publish missing status = %d, want 404: %s", rec.Code, rec.Body.String())
	}

	rec = get(t, server.Handler(), "/api/configuration/"+created.Configuration.ID)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("singular route status = %d, want 404", rec.Code)
	}
	rec = get(t, server.Handler(), "/api/configurations/"+created.Configuration.ID+"/revisions/not-a-number")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad revision status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
}

func TestConfigurationsMutationGuard(t *testing.T) {
	server, _ := newTestServer(t)

	rec := configurationRequest(t, server.Handler(), http.MethodPost, "/api/configurations", fullConfigurationBody(), false)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("unguarded create status = %d, want 403", rec.Code)
	}
	var list configurationsListResponse
	decodeJSON(t, get(t, server.Handler(), "/api/configurations"), &list)
	if len(list.Configurations) != 0 {
		t.Fatalf("unguarded create persisted a configuration: %+v", list.Configurations)
	}

	created := createConfiguration(t, server, fullConfigurationBody())
	rec = configurationRequest(t, server.Handler(), http.MethodPost,
		"/api/configurations/"+created.Configuration.ID+"/revisions",
		`{"expectedRevision":1,"name":"Muted","provider":"","model":"","instructions":[],"components":[],`+
			`"budget":{"contextTokens":0,"maxSteps":0,"concurrency":0},"params":{"temperature":0,"maxOutput":0,"thinking":""}}`,
		false)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("unguarded publish status = %d, want 403", rec.Code)
	}
	var current configurationResponse
	decodeJSON(t, get(t, server.Handler(), "/api/configurations/"+created.Configuration.ID), &current)
	if current.Configuration.LatestRevision != 1 || current.Configuration.Name != "Alpha" {
		t.Fatalf("unguarded publish changed state: %+v", current)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/configurations", strings.NewReader(fullConfigurationBody()))
	req.Header.Set("X-Reassay", "1")
	req.Header.Set("Origin", "https://evil.example")
	rec = httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin create status = %d, want 403", rec.Code)
	}
}

func TestConfigurationsBadRequest(t *testing.T) {
	server, _ := newTestServer(t)
	cases := []struct {
		name string
		body string
	}{
		{"malformed", `{"name":`},
		{"missing name", `{"provider":"p","model":"m","instructions":[],"components":[],` +
			`"budget":{"contextTokens":0,"maxSteps":0,"concurrency":0},"params":{"temperature":0,"maxOutput":0,"thinking":""}}`},
		{"invalid temperature", `{"name":"Bad","provider":"p","model":"m","instructions":[],"components":[],` +
			`"budget":{"contextTokens":0,"maxSteps":0,"concurrency":0},"params":{"temperature":3,"maxOutput":0,"thinking":""}}`},
		{"invalid component", `{"name":"Bad","provider":"p","model":"m","instructions":[],` +
			`"components":[{"kind":"plugin","id":"x","version":"1"}],` +
			`"budget":{"contextTokens":0,"maxSteps":0,"concurrency":0},"params":{"temperature":0,"maxOutput":0,"thinking":""}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := configurationRequest(t, server.Handler(), http.MethodPost, "/api/configurations", tc.body, true)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
			}
			var failure map[string]string
			decodeJSON(t, rec, &failure)
			if failure["error"] == "" {
				t.Fatalf("body = %s", rec.Body.String())
			}
		})
	}

	created := createConfiguration(t, server, fullConfigurationBody())
	rec := configurationRequest(t, server.Handler(), http.MethodPost,
		"/api/configurations/"+created.Configuration.ID+"/revisions", `{"expectedRevision":`, true)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("malformed publish status = %d, want 400", rec.Code)
	}
}

func TestConfigurationsReopenPersistence(t *testing.T) {
	stateDir := t.TempDir()
	configurationsPath := filepath.Join(stateDir, "nested", "configurations.json")
	cfg := Config{
		Root:               t.TempDir(),
		DB:                 filepath.Join(t.TempDir(), "test.db"),
		SetupDir:           t.TempDir(),
		ConfigurationsPath: configurationsPath,
	}
	server, err := Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	created := createConfiguration(t, server, fullConfigurationBody())
	_ = publishConfiguration(t, server, created.Configuration.ID, `{"expectedRevision":1,"name":"Persisted",`+
		`"provider":"openai","model":"gpt-y","persona":"","instructions":["instruction_a"],`+
		`"components":[{"kind":"mcp","id":"mcp_a","version":"2"}],`+
		`"budget":{"contextTokens":1000,"maxSteps":4,"concurrency":1},`+
		`"params":{"temperature":1,"maxOutput":1024,"thinking":"low"}}`)
	if err := server.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	info, err := os.Stat(configurationsPath)
	if err != nil {
		t.Fatalf("Stat configurations file: %v", err)
	}
	if !info.Mode().IsRegular() {
		t.Fatalf("configurations path is not a regular file")
	}

	reopened, err := Open(cfg)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	rec := get(t, reopened.Handler(), "/api/configurations/"+created.Configuration.ID)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET after reopen status = %d: %s", rec.Code, rec.Body.String())
	}
	var got configurationResponse
	decodeJSON(t, rec, &got)
	if got.Configuration.Name != "Persisted" || got.Configuration.LatestRevision != 2 || got.Revision.Model != "gpt-y" {
		t.Fatalf("configuration after reopen = %+v", got)
	}
	rec = get(t, reopened.Handler(), "/api/configurations/"+created.Configuration.ID+"/revisions/1")
	var old configurationResponse
	decodeJSON(t, rec, &old)
	if old.Revision.Model != "gpt-x" || len(old.Revision.Instructions) != 2 {
		t.Fatalf("old revision after reopen = %+v", old.Revision)
	}
}

func TestConfigurationsDefaultPath(t *testing.T) {
	setupDir := t.TempDir()
	server, err := Open(Config{
		Root:     t.TempDir(),
		DB:       filepath.Join(t.TempDir(), "test.db"),
		SetupDir: setupDir,
	})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer server.Close()
	_ = createConfiguration(t, server, fullConfigurationBody())
	path := filepath.Join(setupDir, "configurations.json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("default configurations file: %v", err)
	}
}
