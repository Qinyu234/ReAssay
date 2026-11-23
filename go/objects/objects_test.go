package objects_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"reassay/objects"
)

func TestCreateListGetReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "nested", "objects.json")
	store, err := objects.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer store.Close()

	rootA := t.TempDir()
	workspaceA, err := store.Create(objects.Object{Kind: objects.KindWorkspace, Name: "Workspace A", Root: rootA})
	if err != nil {
		t.Fatalf("create workspace A: %v", err)
	}
	if !strings.HasPrefix(workspaceA.ID, "workspace_") {
		t.Fatalf("workspace id %q lacks kind prefix", workspaceA.ID)
	}
	if len(strings.TrimPrefix(workspaceA.ID, "workspace_")) != 16 {
		t.Fatalf("workspace id %q does not contain 16 hex characters", workspaceA.ID)
	}
	if workspaceA.Version != 1 {
		t.Fatalf("workspace version = %d, want 1", workspaceA.Version)
	}
	if workspaceA.CreatedAt == 0 || workspaceA.UpdatedAt != workspaceA.CreatedAt {
		t.Fatalf("workspace timestamps = %d/%d", workspaceA.CreatedAt, workspaceA.UpdatedAt)
	}

	time.Sleep(2 * time.Millisecond)
	rootB := t.TempDir()
	workspaceB, err := store.Create(objects.Object{Kind: objects.KindWorkspace, Name: "Workspace B", Root: rootB})
	if err != nil {
		t.Fatalf("create workspace B: %v", err)
	}
	if workspaceB.CreatedAt < workspaceA.CreatedAt {
		t.Fatalf("createdAt went backwards: %d then %d", workspaceA.CreatedAt, workspaceB.CreatedAt)
	}

	project, err := store.Create(objects.Object{
		Kind:                   objects.KindProject,
		Name:                   "Project",
		WorkspaceID:            workspaceA.ID,
		DefaultConfigurationID: "configuration_1",
		SessionIDs:             []string{"session_1", "session_2"},
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	experiment, err := store.Create(objects.Object{
		Kind:                      objects.KindExperiment,
		Name:                      "Experiment",
		ProjectID:                 project.ID,
		CandidateConfigurationIDs: []string{"configuration_1", "configuration_2"},
		ScenarioSessionIDs:        []string{"session_1"},
	})
	if err != nil {
		t.Fatalf("create experiment: %v", err)
	}
	if experiment.Status != objects.StatusDraft {
		t.Fatalf("experiment status = %q, want draft", experiment.Status)
	}

	workspaces, err := store.List(objects.KindWorkspace)
	if err != nil {
		t.Fatalf("list workspaces: %v", err)
	}
	if len(workspaces) != 2 {
		t.Fatalf("workspace count = %d, want 2", len(workspaces))
	}
	if workspaces[0].ID != workspaceA.ID || workspaces[1].ID != workspaceB.ID {
		t.Fatalf("workspace order = %s, %s", workspaces[0].ID, workspaces[1].ID)
	}

	projects, err := store.List(objects.KindProject)
	if err != nil {
		t.Fatalf("list projects: %v", err)
	}
	if len(projects) != 1 || !reflect.DeepEqual(projects[0], project) {
		t.Fatalf("project list = %#v, want %#v", projects, project)
	}

	gotProject, err := store.Get(project.ID)
	if err != nil {
		t.Fatalf("get project: %v", err)
	}
	if !reflect.DeepEqual(gotProject, project) {
		t.Fatalf("project = %#v, want %#v", gotProject, project)
	}
	if _, err := store.Get("project_missing"); !errors.Is(err, objects.ErrNotFound) {
		t.Fatalf("get missing error = %v, want ErrNotFound", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read json: %v", err)
	}
	var file struct {
		Objects []map[string]any `json:"objects"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("decode json: %v", err)
	}
	if len(file.Objects) != 4 {
		t.Fatalf("json object count = %d, want 4", len(file.Objects))
	}
	for _, entry := range file.Objects {
		switch entry["kind"] {
		case "workspace":
			if entry["root"] == nil {
				t.Fatal("workspace JSON lacks root")
			}
		case "project":
			if entry["root"] != nil {
				t.Fatalf("project JSON contains root: %#v", entry)
			}
		case "experiment":
			if entry["status"] != "draft" {
				t.Fatalf("experiment JSON status = %#v, want draft", entry["status"])
			}
		}
	}

	if err := store.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	reopened, err := objects.Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()

	for _, want := range []objects.Object{workspaceA, workspaceB, project, experiment} {
		got, err := reopened.Get(want.ID)
		if err != nil {
			t.Fatalf("get %s after reopen: %v", want.ID, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("object %s after reopen = %#v, want %#v", want.ID, got, want)
		}
	}

	reopenedExperiments, err := reopened.List(objects.KindExperiment)
	if err != nil {
		t.Fatalf("list experiments after reopen: %v", err)
	}
	if len(reopenedExperiments) != 1 || !reflect.DeepEqual(reopenedExperiments[0], experiment) {
		t.Fatalf("experiments after reopen = %#v, want %#v", reopenedExperiments, experiment)
	}
}

func TestUpdateCASAndImmutability(t *testing.T) {
	store, err := objects.Open(filepath.Join(t.TempDir(), "objects.json"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer store.Close()

	workspace, err := store.Create(objects.Object{Kind: objects.KindWorkspace, Name: "Original", Root: t.TempDir()})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	updated, err := store.Update(workspace.ID, workspace.Version, func(obj *objects.Object) error {
		obj.Name = "Renamed"
		obj.Root = t.TempDir()
		return nil
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Name != "Renamed" || updated.Root == workspace.Root {
		t.Fatalf("update did not apply: %#v", updated)
	}
	if updated.Version != workspace.Version+1 {
		t.Fatalf("version = %d, want %d", updated.Version, workspace.Version+1)
	}
	if updated.CreatedAt != workspace.CreatedAt {
		t.Fatalf("createdAt changed from %d to %d", workspace.CreatedAt, updated.CreatedAt)
	}
	if updated.UpdatedAt < workspace.UpdatedAt {
		t.Fatalf("updatedAt went backwards: %d then %d", workspace.UpdatedAt, updated.UpdatedAt)
	}

	_, err = store.Update(workspace.ID, workspace.Version, func(obj *objects.Object) error {
		obj.Name = "Stale"
		return nil
	})
	if !errors.Is(err, objects.ErrConflict) {
		t.Fatalf("stale update error = %v, want ErrConflict", err)
	}
	afterConflict, err := store.Get(workspace.ID)
	if err != nil {
		t.Fatalf("get after conflict: %v", err)
	}
	if !reflect.DeepEqual(afterConflict, updated) {
		t.Fatalf("conflicting update changed object: %#v, want %#v", afterConflict, updated)
	}

	abort := errors.New("mutate failed")
	if _, err := store.Update(workspace.ID, updated.Version, func(obj *objects.Object) error {
		obj.Name = "Aborted"
		return abort
	}); !errors.Is(err, abort) {
		t.Fatalf("mutate error = %v, want %v", err, abort)
	}
	afterAbort, err := store.Get(workspace.ID)
	if err != nil {
		t.Fatalf("get after abort: %v", err)
	}
	if !reflect.DeepEqual(afterAbort, updated) {
		t.Fatalf("aborted update changed object: %#v, want %#v", afterAbort, updated)
	}

	protected, err := store.Update(workspace.ID, updated.Version, func(obj *objects.Object) error {
		obj.ID = "tampered"
		obj.Kind = objects.KindExperiment
		obj.CreatedAt = 1
		obj.Version = 99
		obj.Name = "Still Renamed"
		return nil
	})
	if err != nil {
		t.Fatalf("update immutable fields: %v", err)
	}
	if protected.ID != workspace.ID || protected.Kind != objects.KindWorkspace ||
		protected.CreatedAt != workspace.CreatedAt || protected.Version != updated.Version+1 {
		t.Fatalf("immutable fields changed: %#v", protected)
	}

	if _, err := store.Update("workspace_missing", 1, func(obj *objects.Object) error { return nil }); !errors.Is(err, objects.ErrNotFound) {
		t.Fatalf("update missing error = %v, want ErrNotFound", err)
	}
}

func TestDeleteDoesNotCascade(t *testing.T) {
	path := filepath.Join(t.TempDir(), "objects.json")
	store, err := objects.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer store.Close()

	workspace, err := store.Create(objects.Object{Kind: objects.KindWorkspace, Name: "Workspace", Root: t.TempDir()})
	if err != nil {
		t.Fatalf("create workspace: %v", err)
	}
	project, err := store.Create(objects.Object{
		Kind:        objects.KindProject,
		Name:        "Project",
		WorkspaceID: workspace.ID,
		SessionIDs:  []string{"session_a"},
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	if err := store.Delete(workspace.ID); err != nil {
		t.Fatalf("delete workspace: %v", err)
	}
	if _, err := store.Get(workspace.ID); !errors.Is(err, objects.ErrNotFound) {
		t.Fatalf("get deleted workspace error = %v, want ErrNotFound", err)
	}
	remaining, err := store.Get(project.ID)
	if err != nil {
		t.Fatalf("get project after workspace delete: %v", err)
	}
	if !reflect.DeepEqual(remaining, project) {
		t.Fatalf("project changed after workspace delete: %#v, want %#v", remaining, project)
	}
	if remaining.WorkspaceID != workspace.ID {
		t.Fatalf("project workspace link = %q, want %q", remaining.WorkspaceID, workspace.ID)
	}
	if _, err := store.Get("workspace_missing"); !errors.Is(err, objects.ErrNotFound) {
		t.Fatalf("get missing workspace error = %v, want ErrNotFound", err)
	}
	if err := store.Delete("workspace_missing"); !errors.Is(err, objects.ErrNotFound) {
		t.Fatalf("delete missing error = %v, want ErrNotFound", err)
	}

	workspaces, err := store.List(objects.KindWorkspace)
	if err != nil {
		t.Fatalf("list workspaces: %v", err)
	}
	if len(workspaces) != 0 {
		t.Fatalf("workspace count = %d, want 0", len(workspaces))
	}
	projects, err := store.List(objects.KindProject)
	if err != nil {
		t.Fatalf("list projects: %v", err)
	}
	if len(projects) != 1 || !reflect.DeepEqual(projects[0], project) {
		t.Fatalf("projects = %#v, want %#v", projects, project)
	}

	if err := store.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := objects.Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	reloaded, err := reopened.Get(project.ID)
	if err != nil {
		t.Fatalf("get project after reopen: %v", err)
	}
	if !reflect.DeepEqual(reloaded, project) {
		t.Fatalf("project after reopen = %#v, want %#v", reloaded, project)
	}
}

func TestValidation(t *testing.T) {
	store, err := objects.Open(filepath.Join(t.TempDir(), "objects.json"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer store.Close()

	absoluteRoot := t.TempDir()
	cases := []struct {
		name  string
		field string
		obj   objects.Object
	}{
		{"bad kind", "kind", objects.Object{Kind: objects.Kind("planet"), Name: "Name"}},
		{"empty name", "name", objects.Object{Kind: objects.KindWorkspace, Name: "", Root: absoluteRoot}},
		{"whitespace name", "name", objects.Object{Kind: objects.KindWorkspace, Name: "   ", Root: absoluteRoot}},
		{"long name", "name", objects.Object{Kind: objects.KindWorkspace, Name: strings.Repeat("x", 81), Root: absoluteRoot}},
		{"control name", "name", objects.Object{Kind: objects.KindWorkspace, Name: "bad\nname", Root: absoluteRoot}},
		{"empty root", "root", objects.Object{Kind: objects.KindWorkspace, Name: "Name"}},
		{"relative root", "root", objects.Object{Kind: objects.KindWorkspace, Name: "Name", Root: "relative/path"}},
		{"bad status", "status", objects.Object{Kind: objects.KindExperiment, Name: "Experiment", Status: objects.Status("paused")}},
		{"empty project name", "name", objects.Object{Kind: objects.KindProject}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := store.Create(tc.obj)
			if !errors.Is(err, objects.ErrInvalid) {
				t.Fatalf("error = %v, want ErrInvalid", err)
			}
			var validation *objects.ValidationError
			if !errors.As(err, &validation) {
				t.Fatalf("error %v is not a ValidationError", err)
			}
			if validation.Field != tc.field {
				t.Fatalf("field = %q, want %q", validation.Field, tc.field)
			}
		})
	}

	for _, kind := range []objects.Kind{objects.KindWorkspace, objects.KindProject, objects.KindExperiment} {
		all, err := store.List(kind)
		if err != nil {
			t.Fatalf("list %s: %v", kind, err)
		}
		if len(all) != 0 {
			t.Fatalf("%s count after failed creates = %d, want 0", kind, len(all))
		}
	}

	longest, err := store.Create(objects.Object{Kind: objects.KindWorkspace, Name: strings.Repeat("界", 80), Root: absoluteRoot})
	if err != nil {
		t.Fatalf("create 80-character name: %v", err)
	}
	if longest.Name != strings.Repeat("界", 80) {
		t.Fatal("80-character name was not preserved")
	}

	for _, status := range []objects.Status{objects.StatusDraft, objects.StatusRunning, objects.StatusDone, objects.StatusAbandoned} {
		exp, err := store.Create(objects.Object{Kind: objects.KindExperiment, Name: "Experiment", Status: status})
		if err != nil {
			t.Fatalf("create experiment with status %q: %v", status, err)
		}
		if exp.Status != status {
			t.Fatalf("status = %q, want %q", exp.Status, status)
		}
	}
	exp, err := store.Create(objects.Object{Kind: objects.KindExperiment, Name: "Default Status"})
	if err != nil {
		t.Fatalf("create experiment without status: %v", err)
	}
	if exp.Status != objects.StatusDraft {
		t.Fatalf("default status = %q, want draft", exp.Status)
	}
}

func TestConcurrentCreatesSurviveReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "objects.json")
	store, err := objects.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer store.Close()

	const count = 50
	root := t.TempDir()
	errs := make(chan error, count)
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := store.Create(objects.Object{
				Kind: objects.KindWorkspace,
				Name: fmt.Sprintf("Workspace %02d", i),
				Root: root,
			})
			errs <- err
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent create: %v", err)
		}
	}

	if err := store.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := objects.Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()

	all, err := reopened.List(objects.KindWorkspace)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(all) != count {
		t.Fatalf("workspace count = %d, want %d", len(all), count)
	}
	ids := make(map[string]bool, count)
	names := make(map[string]bool, count)
	for _, obj := range all {
		if ids[obj.ID] {
			t.Fatalf("duplicate id %s", obj.ID)
		}
		if names[obj.Name] {
			t.Fatalf("duplicate name %s", obj.Name)
		}
		ids[obj.ID] = true
		names[obj.Name] = true
		if obj.Version != 1 {
			t.Fatalf("version of %s = %d, want 1", obj.ID, obj.Version)
		}
	}
	for i := 0; i < count; i++ {
		if !names[fmt.Sprintf("Workspace %02d", i)] {
			t.Fatalf("missing workspace %02d", i)
		}
	}
}

func TestFilePermissionsAndNoTempFiles(t *testing.T) {
	stateDir := filepath.Join(t.TempDir(), "nested", "state")
	path := filepath.Join(stateDir, "objects.json")
	store, err := objects.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer store.Close()

	workspace, err := store.Create(objects.Object{Kind: objects.KindWorkspace, Name: "Workspace", Root: t.TempDir()})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := store.Update(workspace.ID, workspace.Version, func(obj *objects.Object) error {
		obj.Name = "Renamed"
		return nil
	}); err != nil {
		t.Fatalf("update: %v", err)
	}
	project, err := store.Create(objects.Object{Kind: objects.KindProject, Name: "Project", WorkspaceID: workspace.ID})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	if err := store.Delete(project.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat json: %v", err)
	}
	if !info.Mode().IsRegular() {
		t.Fatalf("json mode = %v, want regular file", info.Mode())
	}
	if runtime.GOOS != "windows" {
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Fatalf("json permissions = %o, want 600", perm)
		}
		dirInfo, err := os.Stat(stateDir)
		if err != nil {
			t.Fatalf("stat state dir: %v", err)
		}
		if perm := dirInfo.Mode().Perm(); perm != 0o700 {
			t.Fatalf("state dir permissions = %o, want 700", perm)
		}
	}

	entries, err := os.ReadDir(stateDir)
	if err != nil {
		t.Fatalf("read state dir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "objects.json" {
		var names []string
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		t.Fatalf("state dir entries = %v, want only objects.json", names)
	}
	for _, entry := range entries {
		if strings.Contains(entry.Name(), ".tmp") || strings.HasPrefix(entry.Name(), ".objects-") {
			t.Fatalf("leftover temp file %s", entry.Name())
		}
	}
}
