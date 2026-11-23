package host

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"reassay/objects"
)

func objectRequest(t *testing.T, handler http.Handler, method, target, body string, guarded bool) *httptest.ResponseRecorder {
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

func createObject(t *testing.T, server *Server, body string) objects.Object {
	t.Helper()
	rec := objectRequest(t, server.Handler(), http.MethodPost, "/api/objects", body, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/objects 状态 = %d，想要 201：%s", rec.Code, rec.Body.String())
	}
	var created objects.Object
	decodeJSON(t, rec, &created)
	return created
}

func TestObjectsLifecycle(t *testing.T) {
	server, _ := newTestServer(t)
	workspaceRoot := t.TempDir()
	workspace := createObject(t, server, fmt.Sprintf(
		`{"kind":"workspace","name":"Workspace","root":%q}`, workspaceRoot,
	))
	if workspace.Kind != objects.KindWorkspace || workspace.Name != "Workspace" || workspace.Root != workspaceRoot {
		t.Fatalf("workspace = %+v", workspace)
	}
	if workspace.Version != 1 || workspace.CreatedAt == 0 || workspace.UpdatedAt != workspace.CreatedAt {
		t.Fatalf("workspace metadata = %+v", workspace)
	}

	project := createObject(t, server, fmt.Sprintf(
		`{"kind":"project","name":"Project","workspaceId":%q,"defaultConfigurationId":"configuration_a","sessionIds":["session_1","session_2"]}`,
		workspace.ID,
	))
	experiment := createObject(t, server, fmt.Sprintf(
		`{"kind":"experiment","name":"Experiment","projectId":%q,"candidateConfigurationIds":["configuration_a","configuration_b"],"scenarioSessionIds":["session_1"],"status":"running"}`,
		project.ID,
	))
	if experiment.Status != objects.StatusRunning {
		t.Fatalf("experiment status = %q", experiment.Status)
	}

	rec := get(t, server.Handler(), "/api/objects")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/objects 状态 = %d，想要 200：%s", rec.Code, rec.Body.String())
	}
	var list objectsListResponse
	decodeJSON(t, rec, &list)
	if len(list.Workspaces) != 1 || len(list.Projects) != 1 || len(list.Experiments) != 1 {
		t.Fatalf("list = %+v", list)
	}
	if list.Workspaces[0].ID != workspace.ID || list.Projects[0].ID != project.ID || list.Experiments[0].ID != experiment.ID {
		t.Fatalf("list ids = %s/%s/%s", list.Workspaces[0].ID, list.Projects[0].ID, list.Experiments[0].ID)
	}

	for _, want := range []objects.Object{workspace, project, experiment} {
		rec = get(t, server.Handler(), "/api/objects/"+want.ID)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s 状态 = %d", want.ID, rec.Code)
		}
		var got objects.Object
		decodeJSON(t, rec, &got)
		if got.ID != want.ID || got.Kind != want.Kind || got.Name != want.Name {
			t.Fatalf("GET %s = %+v", want.ID, got)
		}
	}

	newRoot := t.TempDir()
	rec = objectRequest(t, server.Handler(), http.MethodPatch, "/api/objects/"+workspace.ID, fmt.Sprintf(
		`{"expectedVersion":%d,"name":"Workspace Renamed","root":%q}`, workspace.Version, newRoot,
	), true)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH workspace 状态 = %d，想要 200：%s", rec.Code, rec.Body.String())
	}
	var patchedWorkspace objects.Object
	decodeJSON(t, rec, &patchedWorkspace)
	if patchedWorkspace.Name != "Workspace Renamed" || patchedWorkspace.Root != newRoot || patchedWorkspace.Version != workspace.Version+1 {
		t.Fatalf("patched workspace = %+v", patchedWorkspace)
	}

	rec = objectRequest(t, server.Handler(), http.MethodPatch, "/api/objects/"+project.ID, fmt.Sprintf(
		`{"expectedVersion":%d,"name":"Project Renamed","sessionIds":["session_3"]}`, project.Version,
	), true)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH project 状态 = %d，想要 200：%s", rec.Code, rec.Body.String())
	}
	var patchedProject objects.Object
	decodeJSON(t, rec, &patchedProject)
	if patchedProject.Name != "Project Renamed" || len(patchedProject.SessionIDs) != 1 || patchedProject.SessionIDs[0] != "session_3" {
		t.Fatalf("patched project = %+v", patchedProject)
	}

	rec = objectRequest(t, server.Handler(), http.MethodPatch, "/api/objects/"+experiment.ID, fmt.Sprintf(
		`{"expectedVersion":%d,"name":"Experiment Renamed","status":"done","candidateConfigurationIds":["configuration_c"]}`, experiment.Version,
	), true)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH experiment 状态 = %d，想要 200：%s", rec.Code, rec.Body.String())
	}
	var patchedExperiment objects.Object
	decodeJSON(t, rec, &patchedExperiment)
	if patchedExperiment.Name != "Experiment Renamed" || patchedExperiment.Status != objects.StatusDone {
		t.Fatalf("patched experiment = %+v", patchedExperiment)
	}
	if len(patchedExperiment.CandidateConfigurationIDs) != 1 || patchedExperiment.CandidateConfigurationIDs[0] != "configuration_c" {
		t.Fatalf("patched experiment candidates = %v", patchedExperiment.CandidateConfigurationIDs)
	}

	for _, id := range []string{experiment.ID, project.ID, workspace.ID} {
		rec = objectRequest(t, server.Handler(), http.MethodDelete, "/api/objects/"+id, "", true)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("DELETE %s 状态 = %d，想要 204：%s", id, rec.Code, rec.Body.String())
		}
		if rec.Body.Len() != 0 {
			t.Fatalf("DELETE %s 响应体 = %q，想要空", id, rec.Body.String())
		}
		rec = get(t, server.Handler(), "/api/objects/"+id)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET 已删除 %s 状态 = %d，想要 404", id, rec.Code)
		}
	}

	rec = get(t, server.Handler(), "/api/objects")
	decodeJSON(t, rec, &list)
	if len(list.Workspaces) != 0 || len(list.Projects) != 0 || len(list.Experiments) != 0 {
		t.Fatalf("list after delete = %+v", list)
	}
}

func TestObjectsListByKind(t *testing.T) {
	server, _ := newTestServer(t)
	workspace := createObject(t, server, fmt.Sprintf(
		`{"kind":"workspace","name":"Workspace","root":%q}`, t.TempDir(),
	))
	project := createObject(t, server, fmt.Sprintf(
		`{"kind":"project","name":"Project","workspaceId":%q}`, workspace.ID,
	))

	rec := get(t, server.Handler(), "/api/objects?kind=workspace")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET filtered 状态 = %d，想要 200：%s", rec.Code, rec.Body.String())
	}
	var filtered objectsFilteredResponse
	decodeJSON(t, rec, &filtered)
	if len(filtered.Objects) != 1 || filtered.Objects[0].ID != workspace.ID {
		t.Fatalf("filtered workspaces = %+v", filtered.Objects)
	}

	rec = get(t, server.Handler(), "/api/objects?kind=project")
	decodeJSON(t, rec, &filtered)
	if len(filtered.Objects) != 1 || filtered.Objects[0].ID != project.ID {
		t.Fatalf("filtered projects = %+v", filtered.Objects)
	}

	rec = get(t, server.Handler(), "/api/objects?kind=experiment")
	decodeJSON(t, rec, &filtered)
	if len(filtered.Objects) != 0 {
		t.Fatalf("filtered experiments = %+v", filtered.Objects)
	}

	rec = get(t, server.Handler(), "/api/objects?kind=planet")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("GET invalid kind 状态 = %d，想要 400：%s", rec.Code, rec.Body.String())
	}
}

func TestObjectsStaleVersion(t *testing.T) {
	server, _ := newTestServer(t)
	workspace := createObject(t, server, fmt.Sprintf(
		`{"kind":"workspace","name":"Workspace","root":%q}`, t.TempDir(),
	))

	rec := objectRequest(t, server.Handler(), http.MethodPatch, "/api/objects/"+workspace.ID, fmt.Sprintf(
		`{"expectedVersion":%d,"name":"First Rename"}`, workspace.Version,
	), true)
	if rec.Code != http.StatusOK {
		t.Fatalf("first PATCH 状态 = %d，想要 200：%s", rec.Code, rec.Body.String())
	}

	rec = objectRequest(t, server.Handler(), http.MethodPatch, "/api/objects/"+workspace.ID, fmt.Sprintf(
		`{"expectedVersion":%d,"name":"Stale Rename"}`, workspace.Version,
	), true)
	if rec.Code != http.StatusConflict {
		t.Fatalf("stale PATCH 状态 = %d，想要 409：%s", rec.Code, rec.Body.String())
	}
	var failure map[string]string
	decodeJSON(t, rec, &failure)
	if failure["error"] == "" {
		t.Fatalf("stale PATCH body = %s", rec.Body.String())
	}

	rec = get(t, server.Handler(), "/api/objects/"+workspace.ID)
	var current objects.Object
	decodeJSON(t, rec, &current)
	if current.Name != "First Rename" || current.Version != workspace.Version+1 {
		t.Fatalf("object after stale PATCH = %+v", current)
	}
}

func TestObjectsDeleteWorkspaceKeepsProject(t *testing.T) {
	server, _ := newTestServer(t)
	workspace := createObject(t, server, fmt.Sprintf(
		`{"kind":"workspace","name":"Workspace","root":%q}`, t.TempDir(),
	))
	project := createObject(t, server, fmt.Sprintf(
		`{"kind":"project","name":"Project","workspaceId":%q}`, workspace.ID,
	))

	rec := objectRequest(t, server.Handler(), http.MethodDelete, "/api/objects/"+workspace.ID, "", true)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE workspace 状态 = %d，想要 204：%s", rec.Code, rec.Body.String())
	}

	rec = get(t, server.Handler(), "/api/objects/"+project.ID)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET project 状态 = %d，想要 200：%s", rec.Code, rec.Body.String())
	}
	var remaining objects.Object
	decodeJSON(t, rec, &remaining)
	if remaining.ID != project.ID || remaining.WorkspaceID != workspace.ID {
		t.Fatalf("project after workspace delete = %+v", remaining)
	}

	rec = get(t, server.Handler(), "/api/objects")
	var list objectsListResponse
	decodeJSON(t, rec, &list)
	if len(list.Workspaces) != 0 || len(list.Projects) != 1 || list.Projects[0].ID != project.ID {
		t.Fatalf("list after workspace delete = %+v", list)
	}
}

func TestObjectsMutationGuard(t *testing.T) {
	server, _ := newTestServer(t)
	body := fmt.Sprintf(`{"kind":"workspace","name":"Workspace","root":%q}`, t.TempDir())

	rec := objectRequest(t, server.Handler(), http.MethodPost, "/api/objects", body, false)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST without X-Reassay 状态 = %d，想要 403", rec.Code)
	}
	var list objectsListResponse
	decodeJSON(t, get(t, server.Handler(), "/api/objects"), &list)
	if len(list.Workspaces) != 0 {
		t.Fatalf("unguarded POST created an object: %+v", list.Workspaces)
	}

	workspace := createObject(t, server, body)
	rec = objectRequest(t, server.Handler(), http.MethodPatch, "/api/objects/"+workspace.ID, fmt.Sprintf(
		`{"expectedVersion":%d,"name":"Renamed"}`, workspace.Version,
	), false)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("PATCH without X-Reassay 状态 = %d，想要 403", rec.Code)
	}
	var current objects.Object
	decodeJSON(t, get(t, server.Handler(), "/api/objects/"+workspace.ID), &current)
	if current.Name != workspace.Name {
		t.Fatalf("unguarded PATCH changed object: %+v", current)
	}

	rec = objectRequest(t, server.Handler(), http.MethodDelete, "/api/objects/"+workspace.ID, "", false)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("DELETE without X-Reassay 状态 = %d，想要 403", rec.Code)
	}
	if rec = get(t, server.Handler(), "/api/objects/"+workspace.ID); rec.Code != http.StatusOK {
		t.Fatalf("unguarded DELETE removed object: %d", rec.Code)
	}

	for _, target := range []string{"/api/objects", "/api/objects/" + workspace.ID} {
		rec = objectRequest(t, server.Handler(), http.MethodOptions, target, "", false)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("OPTIONS %s 状态 = %d，想要 404", target, rec.Code)
		}
	}
}

func TestObjectsUnknownID(t *testing.T) {
	server, _ := newTestServer(t)
	const id = "workspace_missing"

	rec := get(t, server.Handler(), "/api/objects/"+id)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET unknown 状态 = %d，想要 404：%s", rec.Code, rec.Body.String())
	}
	var failure map[string]string
	decodeJSON(t, rec, &failure)
	if failure["error"] == "" {
		t.Fatalf("GET unknown body = %s", rec.Body.String())
	}

	rec = objectRequest(t, server.Handler(), http.MethodPatch, "/api/objects/"+id, `{"expectedVersion":1,"name":"Renamed"}`, true)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("PATCH unknown 状态 = %d，想要 404：%s", rec.Code, rec.Body.String())
	}

	rec = objectRequest(t, server.Handler(), http.MethodDelete, "/api/objects/"+id, "", true)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("DELETE unknown 状态 = %d，想要 404：%s", rec.Code, rec.Body.String())
	}
}

func TestObjectsReopenPersistence(t *testing.T) {
	stateDir := t.TempDir()
	objectsPath := filepath.Join(stateDir, "objects.json")
	cfg := Config{
		Root:        t.TempDir(),
		DB:          filepath.Join(t.TempDir(), "test.db"),
		SetupDir:    t.TempDir(),
		ObjectsPath: objectsPath,
	}

	server, err := Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	workspace := createObject(t, server, fmt.Sprintf(
		`{"kind":"workspace","name":"Persisted","root":%q}`, t.TempDir(),
	))
	if err := server.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := Open(cfg)
	if err != nil {
		t.Fatalf("重新 Open: %v", err)
	}
	defer reopened.Close()

	rec := get(t, reopened.Handler(), "/api/objects/"+workspace.ID)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET after reopen 状态 = %d，想要 200：%s", rec.Code, rec.Body.String())
	}
	var got objects.Object
	decodeJSON(t, rec, &got)
	if got.ID != workspace.ID || got.Name != workspace.Name || got.Root != workspace.Root {
		t.Fatalf("object after reopen = %+v，想要 %+v", got, workspace)
	}

	rec = get(t, reopened.Handler(), "/api/objects")
	var list objectsListResponse
	decodeJSON(t, rec, &list)
	if len(list.Workspaces) != 1 || list.Workspaces[0].ID != workspace.ID {
		t.Fatalf("list after reopen = %+v", list)
	}
}
