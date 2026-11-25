package persona

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func testSkill(id string) Skill {
	return Skill{
		ID:           id,
		Name:         "skill " + id,
		Description:  "test skill",
		Instructions: "read before editing.",
		Tools:        []string{"read"},
	}
}

func openCatalog(t *testing.T) (*Catalog, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "personas.json")
	catalog, err := Open(path)
	if err != nil {
		t.Fatalf("open catalog: %v", err)
	}
	return catalog, path
}

func TestSeedDefaults(t *testing.T) {
	catalog, path := openCatalog(t)
	skills := catalog.ListSkills()
	wantSkills := []string{"change", "delegate", "explore", "plan", "run"}
	if len(skills) != len(wantSkills) {
		t.Fatalf("default skill count = %d, want %d", len(skills), len(wantSkills))
	}
	for index, id := range wantSkills {
		if skills[index].ID != id {
			t.Fatalf("skill %d = %q, want %q", index, skills[index].ID, id)
		}
		if skills[index].Revision != 1 {
			t.Fatalf("skill %q revision = %d", id, skills[index].Revision)
		}
	}
	personas := catalog.ListPersonas()
	if len(personas) != 3 {
		t.Fatalf("default persona count = %d, want 3", len(personas))
	}
	byID := map[string]Persona{}
	for _, value := range personas {
		byID[value.ID] = value
	}
	if len(byID["general"].Skills) != 5 || len(byID["implement"].Skills) != 5 {
		t.Fatalf("general/implement should include all skills")
	}
	if len(byID["review"].Skills) != 2 {
		t.Fatalf("review should include only two skills")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("catalog file does not exist: %v", err)
	}
	if info.IsDir() {
		t.Fatal("the catalog path should be a file")
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if len(reopened.ListSkills()) != 5 || len(reopened.ListPersonas()) != 3 {
		t.Fatal("the default catalog should persist across reopen")
	}
}

func TestPublishRevisionsAreImmutable(t *testing.T) {
	catalog, _ := openCatalog(t)
	created, err := catalog.PublishSkill(testSkill("custom"), 0)
	if err != nil {
		t.Fatalf("create skill: %v", err)
	}
	if created.Revision != 1 {
		t.Fatalf("new skill revision = %d", created.Revision)
	}
	updated := testSkill("custom")
	updated.Instructions = "new instructions."
	second, err := catalog.PublishSkill(updated, 1)
	if err != nil {
		t.Fatalf("update skill: %v", err)
	}
	if second.Revision != 2 {
		t.Fatalf("revision after update = %d", second.Revision)
	}
	first, err := catalog.Skill("custom", 1)
	if err != nil {
		t.Fatalf("read the old revision: %v", err)
	}
	if first.Instructions != "read before editing." {
		t.Fatalf("the old revision was overwritten: %q", first.Instructions)
	}
	latest, err := catalog.Skill("custom", 0)
	if err != nil || latest.Revision != 2 || latest.Instructions != "new instructions." {
		t.Fatalf("latest revision = %+v, %v", latest, err)
	}
	if _, err := catalog.PublishSkill(testSkill("custom"), 1); !errors.Is(err, ErrConflict) {
		t.Fatalf("a stale expected value should conflict, got %v", err)
	}
	if _, err := catalog.PublishSkill(testSkill("custom"), 0); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected=0 with an existing id should conflict, got %v", err)
	}
	if _, err := catalog.Skill("custom", 3); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a missing revision should return NotFound, got %v", err)
	}
}

func TestPublishPersonaRevisions(t *testing.T) {
	catalog, _ := openCatalog(t)
	value := Persona{
		ID:          "custom",
		Name:        "Custom",
		Description: "Test",
		Prompt:      "Confirm the facts first.",
		Skills:      []SkillRef{{ID: "explore", Revision: 1}},
		Revision:    99,
	}
	created, err := catalog.PublishPersona(value, 0)
	if err != nil {
		t.Fatalf("create persona: %v", err)
	}
	if created.Revision != 1 {
		t.Fatalf("creation should ignore the input revision, got %d", created.Revision)
	}
	value.Prompt = "Confirm the facts first, then act."
	second, err := catalog.PublishPersona(value, 1)
	if err != nil {
		t.Fatalf("update persona: %v", err)
	}
	if second.Revision != 2 {
		t.Fatalf("revision after update = %d", second.Revision)
	}
	old, err := catalog.Persona("custom", 1)
	if err != nil || old.Prompt != "Confirm the facts first." {
		t.Fatalf("old persona revision = %+v, %v", old, err)
	}
}

func TestResolveOrderDedupeAndDigest(t *testing.T) {
	catalog, _ := openCatalog(t)
	first := testSkill("alpha")
	first.Tools = []string{"read", "bash"}
	first.Instructions = "alpha instructions"
	if _, err := catalog.PublishSkill(first, 0); err != nil {
		t.Fatalf("create alpha: %v", err)
	}
	second := testSkill("beta")
	second.Tools = []string{"bash", "todo"}
	second.Instructions = "beta instructions"
	if _, err := catalog.PublishSkill(second, 0); err != nil {
		t.Fatalf("create beta: %v", err)
	}
	persona := Persona{
		ID:          "custom",
		Name:        "Custom",
		Description: "Test",
		Prompt:      "hint",
		Skills: []SkillRef{
			{ID: "alpha", Revision: 1},
			{ID: "beta", Revision: 0},
		},
	}
	if _, err := catalog.PublishPersona(persona, 0); err != nil {
		t.Fatalf("create persona: %v", err)
	}
	resolved, err := catalog.Resolve("custom", 0, []SkillRef{
		{ID: "beta", Revision: 1},
		{ID: "alpha", Revision: 1},
	})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if resolved.PersonaID != "custom" || resolved.PersonaRevision != 1 || resolved.Prompt != "hint" {
		t.Fatalf("persona info = %+v", resolved)
	}
	if len(resolved.Skills) != 2 || resolved.Skills[0].ID != "alpha" || resolved.Skills[1].ID != "beta" {
		t.Fatalf("skill order = %+v", resolved.Skills)
	}
	if len(resolved.Instructions) != 2 || resolved.Instructions[0] != "alpha instructions" || resolved.Instructions[1] != "beta instructions" {
		t.Fatalf("skill instruction order = %+v", resolved.Instructions)
	}
	wantTools := []string{"read", "bash", "todo"}
	if len(resolved.Tools) != len(wantTools) {
		t.Fatalf("tools = %+v", resolved.Tools)
	}
	for index, tool := range wantTools {
		if resolved.Tools[index] != tool {
			t.Fatalf("tool %d = %q, want %q", index, resolved.Tools[index], tool)
		}
	}
	if len(resolved.Digest) != 64 {
		t.Fatalf("digest length = %d", len(resolved.Digest))
	}
	if _, err := hex.DecodeString(resolved.Digest); err != nil {
		t.Fatalf("digest is not hexadecimal: %v", err)
	}
	again, err := catalog.Resolve("custom", 1, []SkillRef{{ID: "beta"}, {ID: "alpha"}})
	if err != nil {
		t.Fatalf("second resolve: %v", err)
	}
	if again.Digest != resolved.Digest {
		t.Fatalf("the same resolution should yield the same digest: %s vs %s", again.Digest, resolved.Digest)
	}
	changed := persona
	changed.Prompt = "edited hint"
	if _, err := catalog.PublishPersona(changed, 1); err != nil {
		t.Fatalf("update persona: %v", err)
	}
	changedResolved, err := catalog.Resolve("custom", 2, nil)
	if err != nil {
		t.Fatalf("resolve the new revision: %v", err)
	}
	if changedResolved.Digest == resolved.Digest {
		t.Fatal("the digest should change when the prompt changes")
	}
}

func TestUnknownAndInvalid(t *testing.T) {
	catalog, _ := openCatalog(t)
	if _, err := catalog.Persona("missing", 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown persona = %v", err)
	}
	if _, err := catalog.Skill("missing", 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown skill = %v", err)
	}
	if _, err := catalog.Persona("Bad", 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("invalid id = %v", err)
	}
	if _, err := catalog.PublishSkill(Skill{ID: "ok", Name: "", Instructions: "x"}, 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("missing name = %v", err)
	}
	if _, err := catalog.PublishSkill(Skill{ID: "ok", Name: "x", Instructions: ""}, 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("missing description = %v", err)
	}
	if _, err := catalog.PublishPersona(Persona{ID: "ok", Name: "x"}, 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("missing prompt = %v", err)
	}
	if _, err := catalog.PublishPersona(Persona{ID: "ok", Name: "x", Prompt: "y", Skills: []SkillRef{{ID: "BAD"}}}, 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("invalid skill reference = %v", err)
	}
	if _, err := catalog.Resolve("general", 0, []SkillRef{{ID: "missing"}}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("resolve unknown skill = %v", err)
	}
}

func TestConcurrentPublishKeepsOneWinner(t *testing.T) {
	catalog, _ := openCatalog(t)
	if _, err := catalog.PublishSkill(testSkill("race"), 0); err != nil {
		t.Fatalf("create skill: %v", err)
	}
	const workers = 24
	var wg sync.WaitGroup
	results := make(chan error, workers)
	for index := 0; index < workers; index++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			value := testSkill("race")
			value.Description = "concurrent version"
			_, err := catalog.PublishSkill(value, 1)
			results <- err
		}(index)
	}
	wg.Wait()
	close(results)
	winners := 0
	conflicts := 0
	for err := range results {
		switch {
		case err == nil:
			winners++
		case errors.Is(err, ErrConflict):
			conflicts++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if winners != 1 || conflicts != workers-1 {
		t.Fatalf("%d successes, %d conflicts", winners, conflicts)
	}
	latest, err := catalog.Skill("race", 0)
	if err != nil || latest.Revision != 2 {
		t.Fatalf("latest revision = %+v, %v", latest, err)
	}
	if _, err := catalog.Skill("race", 3); !errors.Is(err, ErrNotFound) {
		t.Fatalf("revision 3 should not exist: %v", err)
	}
}

func TestPersistenceAcrossOpen(t *testing.T) {
	catalog, path := openCatalog(t)
	value := testSkill("persisted")
	value.Tools = []string{"read", "edit"}
	if _, err := catalog.PublishSkill(value, 0); err != nil {
		t.Fatalf("create: %v", err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	loaded, err := reopened.Skill("persisted", 0)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if loaded.Revision != 1 || len(loaded.Tools) != 2 || loaded.Tools[1] != "edit" {
		t.Fatalf("persisted content = %+v", loaded)
	}
}

func TestOpenRejectsBrokenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "personas.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}
	if _, err := Open(path); err == nil {
		t.Fatal("malformed JSON should report an error")
	}
}

func TestReloadSeesAnotherCatalogPublish(t *testing.T) {
	catalog, path := openCatalog(t)
	writer, err := Open(path)
	if err != nil {
		t.Fatalf("second open: %v", err)
	}
	published, err := writer.PublishPersona(Persona{ID: "fresh", Name: "new persona", Prompt: "new hint"}, 0)
	if err != nil {
		t.Fatalf("publish new persona: %v", err)
	}
	if _, err := catalog.Persona("fresh", 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("the new persona should not be visible before reload, got %v", err)
	}
	if err := catalog.Reload(); err != nil {
		t.Fatalf("reload: %v", err)
	}
	got, err := catalog.Persona("fresh", 0)
	if err != nil {
		t.Fatalf("cannot read the new persona after reload: %v", err)
	}
	if got.Revision != published.Revision || got.Prompt != "new hint" {
		t.Fatalf("persona after reload = %+v, want %+v", got, published)
	}
}

func TestReloadSeesDirectFileEdit(t *testing.T) {
	catalog, path := openCatalog(t)
	changed := Persona{ID: "general", Name: "General", Prompt: "directly edited hint", Revision: 2}
	raw := storedCatalog{Version: storageVersion, Personas: []personaRecord{{
		ID: "general",
		Revisions: []Persona{
			{ID: "general", Name: "General", Prompt: "old hint", Revision: 1},
			changed,
		},
	}}}
	encoded, err := json.Marshal(raw)
	if err != nil {
		t.Fatalf("encode catalog: %v", err)
	}
	if err := os.WriteFile(path, encoded, 0o600); err != nil {
		t.Fatalf("write the catalog directly: %v", err)
	}
	if err := catalog.Reload(); err != nil {
		t.Fatalf("reload: %v", err)
	}
	got, err := catalog.Persona("general", 0)
	if err != nil {
		t.Fatalf("cannot read the persona after reload: %v", err)
	}
	if got.Revision != 2 || got.Prompt != "directly edited hint" {
		t.Fatalf("persona after reload = %+v", got)
	}
	if _, err := catalog.Persona("review", 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("the old persona should disappear after a full replacement, got %v", err)
	}
}

func TestReloadKeepsOldStateOnBrokenFile(t *testing.T) {
	catalog, path := openCatalog(t)
	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}
	if err := catalog.Reload(); err == nil {
		t.Fatal("reloading a corrupt file should report an error")
	}
	got, err := catalog.Persona("general", 0)
	if err != nil {
		t.Fatalf("reload failed and the old data is unusable: %v", err)
	}
	if got.Prompt == "" {
		t.Fatalf("the old persona content is empty: %+v", got)
	}
	if err := os.Remove(path); err != nil {
		t.Fatalf("delete the catalog file: %v", err)
	}
	if err := catalog.Reload(); err != nil {
		t.Fatalf("reloading a missing file should reset instead of erroring: %v", err)
	}
	if len(catalog.ListPersonas()) != 0 || len(catalog.ListSkills()) != 0 {
		t.Fatalf("the catalog should be empty after the file goes missing: %+v / %+v", catalog.ListPersonas(), catalog.ListSkills())
	}
}

func TestPublishPersonaValidatesSkillRefs(t *testing.T) {
	catalog, _ := openCatalog(t)
	if _, err := catalog.PublishPersona(Persona{
		ID: "bad", Name: "bad", Prompt: "bad.", Skills: []SkillRef{{ID: "missing", Revision: 0}},
	}, 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("a missing skill should return ErrInvalid, got %v", err)
	}
	if _, err := catalog.PublishPersona(Persona{
		ID: "bad", Name: "bad", Prompt: "bad.", Skills: []SkillRef{{ID: "explore", Revision: 99}},
	}, 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("an out-of-range skill revision should return ErrInvalid, got %v", err)
	}
	if _, err := catalog.Persona("bad", 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a validation failure should not leave a persona behind, got %v", err)
	}
	latest, err := catalog.PublishPersona(Persona{
		ID: "good", Name: "good", Prompt: "good.", Skills: []SkillRef{{ID: "explore", Revision: 0}},
	}, 0)
	if err != nil {
		t.Fatalf("revision=0 should accept the latest skill revision: %v", err)
	}
	resolved, err := catalog.Resolve("good", 0, nil)
	if err != nil {
		t.Fatalf("resolve the new persona: %v", err)
	}
	if len(resolved.Skills) != 1 || resolved.Skills[0].ID != "explore" {
		t.Fatalf("resolved skills = %+v", resolved.Skills)
	}
	second, err := catalog.PublishPersona(Persona{ID: "good", Name: "good", Prompt: "good two."}, latest.Revision)
	if err != nil || second.Revision != 2 {
		t.Fatalf("update persona = %+v, %v", second, err)
	}
	if _, err := catalog.PublishPersona(Persona{
		ID: "good", Name: "good", Prompt: "good three.", Skills: []SkillRef{{ID: "explore", Revision: 99}},
	}, 2); !errors.Is(err, ErrInvalid) {
		t.Fatalf("an out-of-range skill revision on update should return ErrInvalid, got %v", err)
	}
}
