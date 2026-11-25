package configuration_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"reassay/configuration"
)

func openStore(t *testing.T, path string) *configuration.Store {
	t.Helper()
	store, err := configuration.Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return store
}

func fullRevision() configuration.Revision {
	return configuration.Revision{
		Provider:     "openai",
		Model:        "gpt-x",
		Persona:      "architect",
		Instructions: []string{"instruction_a", "instruction_b"},
		Components: []configuration.Component{
			{Kind: "mcp", ID: "mcp_a", Version: "1.2.3"},
			{Kind: "skill", ID: "skill_a", Version: "2"},
			{Kind: "tool", ID: "tool_a", Version: "0.1"},
		},
		Budget: configuration.Budget{ContextTokens: 32000, MaxSteps: 8, Concurrency: 3},
		Params: configuration.Params{Temperature: 0.7, MaxOutput: 2048, Thinking: "medium"},
	}
}

func TestOpenCreatePersistReload(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "state")
	path := filepath.Join(dir, "configurations.json")
	store := openStore(t, path)

	first, firstRevision, err := store.Create("Alpha", fullRevision())
	if err != nil {
		t.Fatalf("Create Alpha: %v", err)
	}
	if !strings.HasPrefix(first.ID, "configuration_") {
		t.Fatalf("id = %q", first.ID)
	}
	if len(strings.TrimPrefix(first.ID, "configuration_")) != 16 {
		t.Fatalf("id %q does not contain 16 hex characters", first.ID)
	}
	if first.LatestRevision != 1 || firstRevision.Revision != 1 {
		t.Fatalf("first = %+v revision = %+v", first, firstRevision)
	}
	if first.CreatedAt == 0 || first.UpdatedAt != first.CreatedAt {
		t.Fatalf("timestamps = %d/%d", first.CreatedAt, first.UpdatedAt)
	}
	if firstRevision.CreatedAt != first.CreatedAt {
		t.Fatalf("revision timestamp = %d, config timestamp = %d", firstRevision.CreatedAt, first.CreatedAt)
	}
	if !reflect.DeepEqual(firstRevision, withRevisionIdentity(fullRevision(), 1, first.CreatedAt)) {
		t.Fatalf("first revision = %#v", firstRevision)
	}

	time.Sleep(2 * time.Millisecond)
	second, _, err := store.Create("Beta", configuration.Revision{})
	if err != nil {
		t.Fatalf("Create Beta: %v", err)
	}
	if second.CreatedAt < first.CreatedAt {
		t.Fatalf("createdAt went backwards: %d then %d", first.CreatedAt, second.CreatedAt)
	}

	list, err := store.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 2 || list[0].ID != first.ID || list[1].ID != second.ID {
		t.Fatalf("list = %+v", list)
	}

	got, latest, err := store.Get(first.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !reflect.DeepEqual(got, first) || !reflect.DeepEqual(latest, firstRevision) {
		t.Fatalf("Get = %+v / %+v", got, latest)
	}

	_, emptyRevision, err := store.Get(second.ID)
	if err != nil {
		t.Fatalf("Get empty: %v", err)
	}
	if emptyRevision.Instructions == nil || emptyRevision.Components == nil {
		t.Fatalf("nil slices were not normalized: %+v", emptyRevision)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if runtime.GOOS != "windows" {
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Fatalf("file permissions = %o, want 600", perm)
		}
		dirInfo, err := os.Stat(dir)
		if err != nil {
			t.Fatalf("Stat dir: %v", err)
		}
		if perm := dirInfo.Mode().Perm(); perm != 0o700 {
			t.Fatalf("dir permissions = %o, want 700", perm)
		}
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	var file struct {
		Configurations []map[string]json.RawMessage `json:"configurations"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("decode file: %v", err)
	}
	if len(file.Configurations) != 2 {
		t.Fatalf("file configurations = %d", len(file.Configurations))
	}
	for _, key := range []string{"id", "name", "latestRevision", "createdAt", "updatedAt", "revisions"} {
		if _, ok := file.Configurations[0][key]; !ok {
			t.Fatalf("configuration JSON lacks %q: %s", key, raw)
		}
	}
	var storedRevision map[string]json.RawMessage
	if err := json.Unmarshal(file.Configurations[0]["revisions"], &storedRevision); err == nil {
		t.Fatalf("revisions decoded as object, want array")
	}
	var revisions []map[string]json.RawMessage
	if err := json.Unmarshal(file.Configurations[0]["revisions"], &revisions); err != nil {
		t.Fatalf("decode revisions: %v", err)
	}
	for _, key := range []string{
		"revision", "createdAt", "provider", "model", "persona", "instructions",
		"components", "budget", "params",
	} {
		if _, ok := revisions[0][key]; !ok {
			t.Fatalf("revision JSON lacks %q: %s", key, raw)
		}
	}

	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	reopened := openStore(t, path)
	reloaded, reloadedRevision, err := reopened.Get(first.ID)
	if err != nil {
		t.Fatalf("Get after reopen: %v", err)
	}
	if !reflect.DeepEqual(reloaded, first) || !reflect.DeepEqual(reloadedRevision, firstRevision) {
		t.Fatalf("after reopen = %+v / %+v", reloaded, reloadedRevision)
	}
}

func TestPublishKeepsImmutableRevisions(t *testing.T) {
	store := openStore(t, filepath.Join(t.TempDir(), "configurations.json"))
	created, original, err := store.Create("Draft", fullRevision())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	nextContent := fullRevision()
	nextContent.Model = "gpt-y"
	nextContent.Instructions = []string{"instruction_c"}
	nextContent.Params.Temperature = 1.1
	published, latest, err := store.Publish(created.ID, 1, "Published", nextContent)
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if published.LatestRevision != 2 || latest.Revision != 2 {
		t.Fatalf("published = %+v revision = %+v", published, latest)
	}
	if published.Name != "Published" || published.CreatedAt != created.CreatedAt {
		t.Fatalf("published metadata = %+v", published)
	}
	if latest.Model != "gpt-y" || len(latest.Instructions) != 1 || latest.Instructions[0] != "instruction_c" {
		t.Fatalf("latest revision = %+v", latest)
	}

	old, err := store.Revision(created.ID, 1)
	if err != nil {
		t.Fatalf("Revision 1: %v", err)
	}
	if !reflect.DeepEqual(old, original) {
		t.Fatalf("revision 1 changed from %#v to %#v", original, old)
	}
	persistedOld, err := store.Revision(created.ID, 1)
	if err != nil {
		t.Fatalf("Revision 1 again: %v", err)
	}
	if !reflect.DeepEqual(persistedOld, original) {
		t.Fatalf("revision 1 no longer immutable: %#v", persistedOld)
	}

	metas, err := store.Revisions(created.ID)
	if err != nil {
		t.Fatalf("Revisions: %v", err)
	}
	if len(metas) != 2 || metas[0].Revision != 2 || metas[1].Revision != 1 {
		t.Fatalf("revision history = %+v", metas)
	}
	if _, err := store.Revision(created.ID, 99); !errors.Is(err, configuration.ErrNotFound) {
		t.Fatalf("Revision 99 error = %v, want ErrNotFound", err)
	}

	if _, _, err := store.Publish(created.ID, 1, "Stale", fullRevision()); !errors.Is(err, configuration.ErrConflict) {
		t.Fatalf("stale Publish error = %v, want ErrConflict", err)
	}
	current, currentRevision, err := store.Get(created.ID)
	if err != nil {
		t.Fatalf("Get after conflict: %v", err)
	}
	if current.LatestRevision != 2 || currentRevision.Revision != 2 || current.Name != "Published" {
		t.Fatalf("stale Publish changed state: %+v / %+v", current, currentRevision)
	}
	if _, _, err := store.Publish("configuration_missing", 1, "Missing", configuration.Revision{}); !errors.Is(err, configuration.ErrNotFound) {
		t.Fatalf("Publish missing error = %v, want ErrNotFound", err)
	}
}

func TestConcurrentPublishSingleWinner(t *testing.T) {
	store := openStore(t, filepath.Join(t.TempDir(), "configurations.json"))
	created, _, err := store.Create("Race", fullRevision())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	const count = 32
	type result struct {
		provider string
		revision configuration.Revision
		config   configuration.Configuration
		err      error
	}
	results := make(chan result, count)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			content := fullRevision()
			content.Provider = fmt.Sprintf("provider-%02d", i)
			name := fmt.Sprintf("Race %02d", i)
			<-start
			config, revision, err := store.Publish(created.ID, 1, name, content)
			results <- result{provider: content.Provider, revision: revision, config: config, err: err}
		}(i)
	}
	close(start)
	wg.Wait()
	close(results)

	winners := 0
	conflicts := 0
	var winner result
	for got := range results {
		switch {
		case got.err == nil:
			winners++
			winner = got
		case errors.Is(got.err, configuration.ErrConflict):
			conflicts++
		default:
			t.Fatalf("concurrent Publish: %v", got.err)
		}
	}
	if winners != 1 || conflicts != count-1 {
		t.Fatalf("winners = %d conflicts = %d, want 1/%d", winners, conflicts, count-1)
	}
	if winner.revision.Revision != 2 || winner.config.LatestRevision != 2 {
		t.Fatalf("winner revision = %+v config = %+v", winner.revision, winner.config)
	}
	current, currentRevision, err := store.Get(created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if current.LatestRevision != 2 || currentRevision.Provider != winner.provider {
		t.Fatalf("state after race = %+v / %+v", current, currentRevision)
	}
	metas, err := store.Revisions(created.ID)
	if err != nil {
		t.Fatalf("Revisions: %v", err)
	}
	if len(metas) != 2 {
		t.Fatalf("revision count = %d, want 2", len(metas))
	}
}

func TestValidation(t *testing.T) {
	store := openStore(t, filepath.Join(t.TempDir(), "configurations.json"))
	cases := []struct {
		name    string
		config  string
		content configuration.Revision
		field   string
	}{
		{"empty name", "", configuration.Revision{}, "name"},
		{"whitespace name", "   ", configuration.Revision{}, "name"},
		{"long name", strings.Repeat("é", 81), configuration.Revision{}, "name"},
		{"control name", "bad\nname", configuration.Revision{}, "name"},
		{"long provider", "Name", configuration.Revision{Provider: strings.Repeat("x", 201)}, "provider"},
		{"control model", "Name", configuration.Revision{Model: "bad\tmodel"}, "model"},
		{"long persona", "Name", configuration.Revision{Persona: strings.Repeat("x", 201)}, "persona"},
		{"too many instructions", "Name", revisionWithInstructions(101), "instructions"},
		{"empty instruction", "Name", revisionWithInstructions(1), "instructions[0]"},
		{"long instruction", "Name", configuration.Revision{Instructions: []string{strings.Repeat("x", 201)}}, "instructions[0]"},
		{"bad component kind", "Name", configuration.Revision{Components: []configuration.Component{{Kind: "plugin", ID: "x"}}}, "components[0].kind"},
		{"empty component id", "Name", configuration.Revision{Components: []configuration.Component{{Kind: "mcp", ID: ""}}}, "components[0].id"},
		{"long component id", "Name", configuration.Revision{Components: []configuration.Component{{Kind: "tool", ID: strings.Repeat("x", 201)}}}, "components[0].id"},
		{"negative context", "Name", configuration.Revision{Budget: configuration.Budget{ContextTokens: -1}}, "budget.contextTokens"},
		{"negative steps", "Name", configuration.Revision{Budget: configuration.Budget{MaxSteps: -1}}, "budget.maxSteps"},
		{"too many steps", "Name", configuration.Revision{Budget: configuration.Budget{MaxSteps: 10001}}, "budget.maxSteps"},
		{"negative concurrency", "Name", configuration.Revision{Budget: configuration.Budget{Concurrency: -1}}, "budget.concurrency"},
		{"too much concurrency", "Name", configuration.Revision{Budget: configuration.Budget{Concurrency: 10001}}, "budget.concurrency"},
		{"low temperature", "Name", configuration.Revision{Params: configuration.Params{Temperature: -0.01}}, "params.temperature"},
		{"high temperature", "Name", configuration.Revision{Params: configuration.Params{Temperature: 2.01}}, "params.temperature"},
		{"nan temperature", "Name", configuration.Revision{Params: configuration.Params{Temperature: math.NaN()}}, "params.temperature"},
		{"infinite temperature", "Name", configuration.Revision{Params: configuration.Params{Temperature: math.Inf(1)}}, "params.temperature"},
		{"negative max output", "Name", configuration.Revision{Params: configuration.Params{MaxOutput: -1}}, "params.maxOutput"},
		{"bad thinking", "Name", configuration.Revision{Params: configuration.Params{Thinking: "max"}}, "params.thinking"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := store.Create(tc.config, tc.content)
			if !errors.Is(err, configuration.ErrInvalid) {
				t.Fatalf("error = %v, want ErrInvalid", err)
			}
			var validation *configuration.ValidationError
			if !errors.As(err, &validation) {
				t.Fatalf("error %v is not a ValidationError", err)
			}
			if validation.Field != tc.field {
				t.Fatalf("field = %q, want %q", validation.Field, tc.field)
			}
		})
	}

	list, err := store.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("invalid creates persisted %d configurations", len(list))
	}

	longest := strings.Repeat("é", 80)
	valid, _, err := store.Create(longest, configuration.Revision{
		Provider: strings.Repeat("x", 200),
		Model:    "",
		Persona:  strings.Repeat("x", 200),
		Instructions: []string{
			strings.Repeat("x", 200),
		},
		Components: []configuration.Component{{Kind: "mcp", ID: strings.Repeat("x", 200), Version: ""}},
		Budget:     configuration.Budget{ContextTokens: 0, MaxSteps: 10000, Concurrency: 10000},
		Params:     configuration.Params{Temperature: 2, MaxOutput: 0, Thinking: ""},
	})
	if err != nil {
		t.Fatalf("Create boundary values: %v", err)
	}
	if valid.Name != longest {
		t.Fatalf("name changed to %q", valid.Name)
	}

	for _, thinking := range []string{"low", "medium", "high"} {
		if _, _, err := store.Create("Thinking", configuration.Revision{
			Params: configuration.Params{Thinking: thinking},
		}); err != nil {
			t.Fatalf("Create thinking %q: %v", thinking, err)
		}
	}
}

func TestPersonaComponentPublishAndReadBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "configurations.json")
	store := openStore(t, path)

	content := fullRevision()
	content.Components = append(content.Components, configuration.Component{
		Kind:    "persona",
		ID:      "persona_architect",
		Version: "7",
	})
	created, firstRevision, err := store.Create("Persona", content)
	if err != nil {
		t.Fatalf("Create with persona component: %v", err)
	}
	wantFirst := configuration.Component{Kind: "persona", ID: "persona_architect", Version: "7"}
	if len(firstRevision.Components) == 0 || firstRevision.Components[len(firstRevision.Components)-1] != wantFirst {
		t.Fatalf("persona component not read back on Create: %+v", firstRevision.Components)
	}

	nextContent := fullRevision()
	nextContent.Components = []configuration.Component{
		{Kind: "persona", ID: "persona_reviewer", Version: "9"},
	}
	published, latest, err := store.Publish(created.ID, 1, "Persona v2", nextContent)
	if err != nil {
		t.Fatalf("Publish with persona component: %v", err)
	}
	if published.LatestRevision != 2 || latest.Revision != 2 {
		t.Fatalf("published = %+v revision = %+v", published, latest)
	}
	wantLatest := configuration.Component{Kind: "persona", ID: "persona_reviewer", Version: "9"}
	if len(latest.Components) != 1 || latest.Components[0] != wantLatest {
		t.Fatalf("persona component not read back on Publish: %+v", latest.Components)
	}

	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	reopened := openStore(t, path)
	_, reloaded, err := reopened.Get(created.ID)
	if err != nil {
		t.Fatalf("Get after reopen: %v", err)
	}
	if len(reloaded.Components) != 1 || reloaded.Components[0] != wantLatest {
		t.Fatalf("persona component not read back after reopen: %+v", reloaded.Components)
	}
	old, err := reopened.Revision(created.ID, 1)
	if err != nil {
		t.Fatalf("Revision 1 after reopen: %v", err)
	}
	if len(old.Components) == 0 || old.Components[len(old.Components)-1] != wantFirst {
		t.Fatalf("revision 1 persona component changed: %+v", old.Components)
	}
}

func TestUnknownComponentKindRejected(t *testing.T) {
	store := openStore(t, filepath.Join(t.TempDir(), "configurations.json"))
	unknown := fullRevision()
	unknown.Components = []configuration.Component{{Kind: "plugin", ID: "plugin_a", Version: "1"}}
	for _, kind := range []string{"agent", "prompt", "PERSONA", ""} {
		content := fullRevision()
		content.Components = []configuration.Component{{Kind: kind, ID: "component_a", Version: "1"}}
		_, _, err := store.Create("Unknown kind", content)
		if !errors.Is(err, configuration.ErrInvalid) {
			t.Fatalf("Create kind %q error = %v, want ErrInvalid", kind, err)
		}
		var validation *configuration.ValidationError
		if !errors.As(err, &validation) || validation.Field != "components[0].kind" {
			t.Fatalf("Create kind %q error = %v, want components[0].kind", kind, err)
		}
	}

	created, original, err := store.Create("Draft", fullRevision())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, _, err := store.Publish(created.ID, 1, "Bad", unknown); !errors.Is(err, configuration.ErrInvalid) {
		t.Fatalf("Publish unknown kind error = %v, want ErrInvalid", err)
	}
	current, revision, err := store.Get(created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if current.LatestRevision != 1 || !reflect.DeepEqual(revision, original) {
		t.Fatalf("failed Publish changed state: %+v / %+v", current, revision)
	}
}

func TestPublishValidatesAndKeepsLatestOnFailure(t *testing.T) {
	store := openStore(t, filepath.Join(t.TempDir(), "configurations.json"))
	created, _, err := store.Create("Draft", fullRevision())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, _, err := store.Publish(created.ID, 1, "", fullRevision()); !errors.Is(err, configuration.ErrInvalid) {
		t.Fatalf("Publish empty name error = %v, want ErrInvalid", err)
	}
	invalid := fullRevision()
	invalid.Params.Temperature = 3
	if _, _, err := store.Publish(created.ID, 1, "Bad", invalid); !errors.Is(err, configuration.ErrInvalid) {
		t.Fatalf("Publish invalid content error = %v, want ErrInvalid", err)
	}
	current, revision, err := store.Get(created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if current.LatestRevision != 1 || revision.Revision != 1 || current.Name != "Draft" {
		t.Fatalf("failed Publish changed state: %+v / %+v", current, revision)
	}
}

func TestCorruptFileRejected(t *testing.T) {
	valid := `{"id":"configuration_a","name":"A","latestRevision":1,"createdAt":1,"updatedAt":1,"revisions":[{"revision":1,"createdAt":1,"provider":"","model":"","persona":"","instructions":[],"components":[],"budget":{"contextTokens":0,"maxSteps":0,"concurrency":0},"params":{"temperature":0,"maxOutput":0,"thinking":""}}]}`
	wrapped := `{"configurations":[` + valid + `]}`
	cases := []struct {
		name string
		data string
	}{
		{"malformed", `{"configurations":[`},
		{"null", `null`},
		{"array", `[]`},
		{"empty id", `{"configurations":[{"id":""}]}`},
		{"duplicate id", `{"configurations":[` + valid + `,` + valid + `]}`},
		{"revision mismatch", strings.Replace(wrapped, `"latestRevision":1`, `"latestRevision":2`, 1)},
		{"bad revision sequence", strings.Replace(wrapped, `"revision":1`, `"revision":2`, 1)},
		{"empty name", strings.Replace(wrapped, `"name":"A"`, `"name":""`, 1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "configurations.json")
			if err := os.WriteFile(path, []byte(tc.data), 0o600); err != nil {
				t.Fatalf("WriteFile: %v", err)
			}
			store, err := configuration.Open(path)
			if err == nil {
				store.Close()
				t.Fatalf("Open accepted corrupt file: %s", tc.data)
			}
		})
	}
}

func TestReloadSeesRevisionPublishedByAnotherStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "configurations.json")
	first := openStore(t, path)
	created, _, err := first.Create("Draft", fullRevision())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	second, err := configuration.Open(path)
	if err != nil {
		t.Fatalf("Open second: %v", err)
	}
	t.Cleanup(func() {
		if err := second.Close(); err != nil {
			t.Errorf("Close second: %v", err)
		}
	})
	nextContent := fullRevision()
	nextContent.Model = "gpt-z"
	nextContent.Instructions = []string{"instruction_remote"}
	if _, _, err := second.Publish(created.ID, 1, "Published elsewhere", nextContent); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	if _, err := first.Revision(created.ID, 2); !errors.Is(err, configuration.ErrNotFound) {
		t.Fatalf("revision 2 before Reload error = %v, want ErrNotFound", err)
	}
	if err := first.Reload(); err != nil {
		t.Fatalf("Reload: %v", err)
	}
	published, err := first.Revision(created.ID, 2)
	if err != nil {
		t.Fatalf("Revision 2 after Reload: %v", err)
	}
	if published.Model != "gpt-z" || len(published.Instructions) != 1 || published.Instructions[0] != "instruction_remote" {
		t.Fatalf("reloaded revision 2 = %+v", published)
	}
	latestConfig, latest, err := first.Get(created.ID)
	if err != nil {
		t.Fatalf("Get after Reload: %v", err)
	}
	if latestConfig.LatestRevision != 2 || latest.Revision != 2 {
		t.Fatalf("latest after Reload = %+v / %+v", latestConfig, latest)
	}
}

func TestReloadCorruptFileKeepsPreviousState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "configurations.json")
	store := openStore(t, path)
	created, original, err := store.Create("Draft", fullRevision())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := os.WriteFile(path, []byte(`{"configurations":[`), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := store.Reload(); err == nil {
		t.Fatal("Reload accepted a corrupt file")
	}
	list, err := store.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 || list[0].ID != created.ID {
		t.Fatalf("list after failed Reload = %+v", list)
	}
	current, revision, err := store.Get(created.ID)
	if err != nil {
		t.Fatalf("Get after failed Reload: %v", err)
	}
	if !reflect.DeepEqual(current, created) || !reflect.DeepEqual(revision, original) {
		t.Fatalf("state after failed Reload = %+v / %+v", current, revision)
	}
}

func TestReloadEmptyOrMissingFileYieldsEmptyList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "configurations.json")
	store := openStore(t, path)
	if _, _, err := store.Create("Draft", fullRevision()); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := os.WriteFile(path, []byte("  \n"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := store.Reload(); err != nil {
		t.Fatalf("Reload empty: %v", err)
	}
	list, err := store.List()
	if err != nil {
		t.Fatalf("List after empty Reload: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("list after empty Reload = %+v", list)
	}
	if err := os.Remove(path); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if err := store.Reload(); err != nil {
		t.Fatalf("Reload missing: %v", err)
	}
	list, err = store.List()
	if err != nil {
		t.Fatalf("List after missing Reload: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("list after missing Reload = %+v", list)
	}
}

func withRevisionIdentity(content configuration.Revision, revision, createdAt int64) configuration.Revision {
	content.Revision = revision
	content.CreatedAt = createdAt
	return content
}

func revisionWithInstructions(count int) configuration.Revision {
	instructions := make([]string, count)
	for i := range instructions {
		instructions[i] = fmt.Sprintf("instruction_%03d", i)
	}
	if count == 1 {
		instructions[0] = "   "
	}
	return configuration.Revision{Instructions: instructions}
}

func digestOfRevision(t *testing.T, content configuration.Revision) string {
	t.Helper()
	got, err := configuration.Digest(content)
	if err != nil {
		t.Fatalf("Digest: %v", err)
	}
	return got
}

func TestConfigurationDigestEqualContent(t *testing.T) {
	first := digestOfRevision(t, fullRevision())
	second := digestOfRevision(t, fullRevision())
	if first != second {
		t.Fatalf("identical content produced different digests: %s and %s", first, second)
	}
	if len(first) != 64 {
		t.Fatalf("digest length = %d, want 64: %s", len(first), first)
	}
	if first != strings.ToLower(first) {
		t.Fatalf("digest is not lowercase hexadecimal: %s", first)
	}
}

func TestConfigurationDigestIgnoresMetadata(t *testing.T) {
	first := fullRevision()
	first.Revision = 1
	first.CreatedAt = 100
	second := fullRevision()
	second.Revision = 99
	second.CreatedAt = 200
	if digestOfRevision(t, first) != digestOfRevision(t, second) {
		t.Fatal("Revision/CreatedAt should not affect the digest")
	}
}

func TestConfigurationDigestNormalizesNilSlices(t *testing.T) {
	withNil := fullRevision()
	withNil.Instructions = nil
	withNil.Components = nil
	withEmpty := fullRevision()
	withEmpty.Instructions = []string{}
	withEmpty.Components = []configuration.Component{}
	if digestOfRevision(t, withNil) != digestOfRevision(t, withEmpty) {
		t.Fatal("nil and empty slices should produce the same digest")
	}
}

func TestConfigurationDigestSensitiveToSemanticFields(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*configuration.Revision)
	}{
		{"provider", func(r *configuration.Revision) { r.Provider = "anthropic" }},
		{"model", func(r *configuration.Revision) { r.Model = "gpt-y" }},
		{"persona", func(r *configuration.Revision) { r.Persona = "reviewer" }},
		{"instruction", func(r *configuration.Revision) { r.Instructions[0] = "instruction_changed" }},
		{"extra instruction", func(r *configuration.Revision) { r.Instructions = append(r.Instructions, "instruction_c") }},
		{"component kind", func(r *configuration.Revision) { r.Components[0].Kind = "tool" }},
		{"component id", func(r *configuration.Revision) { r.Components[0].ID = "mcp_b" }},
		{"component version", func(r *configuration.Revision) { r.Components[0].Version = "9.9.9" }},
		{"extra component", func(r *configuration.Revision) {
			r.Components = append(r.Components, configuration.Component{Kind: "mcp", ID: "mcp_b"})
		}},
		{"context tokens", func(r *configuration.Revision) { r.Budget.ContextTokens++ }},
		{"max steps", func(r *configuration.Revision) { r.Budget.MaxSteps++ }},
		{"concurrency", func(r *configuration.Revision) { r.Budget.Concurrency++ }},
		{"temperature", func(r *configuration.Revision) { r.Params.Temperature += 0.1 }},
		{"max output", func(r *configuration.Revision) { r.Params.MaxOutput++ }},
		{"thinking", func(r *configuration.Revision) { r.Params.Thinking = "high" }},
	}
	base := digestOfRevision(t, fullRevision())
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := fullRevision()
			tc.mutate(&changed)
			if got := digestOfRevision(t, changed); got == base {
				t.Fatalf("digest did not change after %s changed: %s", tc.name, got)
			}
		})
	}
}

func TestConfigurationDigestInstructionOrder(t *testing.T) {
	forward := fullRevision()
	reversed := fullRevision()
	reversed.Instructions = []string{"instruction_b", "instruction_a"}
	if digestOfRevision(t, forward) == digestOfRevision(t, reversed) {
		t.Fatal("instruction order should affect the digest")
	}
}

func TestConfigurationDigestComponentOrder(t *testing.T) {
	forward := fullRevision()
	reversed := fullRevision()
	reversed.Components = []configuration.Component{
		forward.Components[2],
		forward.Components[1],
		forward.Components[0],
	}
	if digestOfRevision(t, forward) == digestOfRevision(t, reversed) {
		t.Fatal("component order should affect the digest")
	}
}
