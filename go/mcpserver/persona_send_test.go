package mcpserver_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reassay/configuration"
	"reassay/mcpserver"
	"reassay/modelserver"
	"reassay/persona"
	"reassay/store"
)

func openTestPersonas(t *testing.T) (string, *persona.Catalog) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "personas.json")
	catalog, err := persona.Open(path)
	if err != nil {
		t.Fatalf("open persona catalog: %v", err)
	}
	return path, catalog
}

func publishTestSkill(t *testing.T, catalog *persona.Catalog, value persona.Skill) persona.Skill {
	t.Helper()
	published, err := catalog.PublishSkill(value, 0)
	if err != nil {
		t.Fatalf("publish skill: %v", err)
	}
	return published
}

func publishTestPersona(t *testing.T, catalog *persona.Catalog, value persona.Persona, expected int64) persona.Persona {
	t.Helper()
	published, err := catalog.PublishPersona(value, expected)
	if err != nil {
		t.Fatalf("publish persona: %v", err)
	}
	return published
}

func TestSendPersonaComponentPinsRevision(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "pinned."})
	path, catalog := openTestPersonas(t)
	publishTestPersona(t, catalog, persona.Persona{ID: "pin", Name: "Pinned", Prompt: "first version persona"}, 0)
	publishTestPersona(t, catalog, persona.Persona{ID: "pin", Name: "Pinned", Prompt: "second version persona"}, 1)
	configPath, configurationValue, _, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1", Persona: "pin",
		Components: []configuration.Component{{Kind: "persona", ID: "pin", Version: "1"}},
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = configPath
		cfg.PersonasPath = path
	}, nil)

	body := configurationBody(t, "use the pinned persona", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	requests := fake.requests()
	if len(requests) != 1 {
		t.Fatalf("model was called %d times, want 1", len(requests))
	}
	if !strings.Contains(requests[0].System, "first version persona") {
		t.Fatalf("system did not use the pinned persona revision 1:\n%s", requests[0].System)
	}
	if strings.Contains(requests[0].System, "second version persona") {
		t.Fatalf("system used persona revision 2:\n%s", requests[0].System)
	}
	reply := decodeSend(t, raw)
	if reply.Configuration == nil {
		t.Fatal("the response is missing the configuration binding")
	}
	if reply.Configuration.PersonaID != "pin" || reply.Configuration.PersonaRevision != 1 {
		t.Fatalf("bound persona = %q@%d, want pin@1", reply.Configuration.PersonaID, reply.Configuration.PersonaRevision)
	}
	if !hexDigest(reply.Configuration.PersonaDigest) {
		t.Fatalf("bound persona digest = %q, want 64 hex characters", reply.Configuration.PersonaDigest)
	}

	var contextEvent *store.Event
	events := f.files(t).Events
	for index := range events {
		if events[index].Type == "context" {
			contextEvent = &events[index]
		}
	}
	if contextEvent == nil {
		t.Fatal("no context events")
	}
	if contextEvent.Persona != "pin" || contextEvent.PersonaRevision != 1 || contextEvent.PersonaDigest == "" {
		t.Fatalf("context event persona audit = %q@%d/%q", contextEvent.Persona, contextEvent.PersonaRevision, contextEvent.PersonaDigest)
	}
}

func TestSendAddsSkillBeyondPersona(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "did it by the skill."})
	path, catalog := openTestPersonas(t)
	publishTestSkill(t, catalog, persona.Skill{
		ID: "docs", Name: "Look up docs", Instructions: "check local docs first.", Tools: []string{"read"},
	})
	publishTestPersona(t, catalog, persona.Persona{ID: "base", Name: "Base", Prompt: "base persona."}, 0)
	configPath, configurationValue, _, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1", Persona: "base",
		Components: []configuration.Component{{Kind: "skill", ID: "docs", Version: "1"}},
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = configPath
		cfg.PersonasPath = path
	}, nil)

	body := configurationBody(t, "look it up", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	requests := fake.requests()
	if len(requests) != 1 {
		t.Fatalf("model was called %d times, want 1", len(requests))
	}
	if !strings.Contains(requests[0].System, "base persona") || !strings.Contains(requests[0].System, "check local docs first") {
		t.Fatalf("system did not include both the persona and the appended skill:\n%s", requests[0].System)
	}
	if len(requests[0].Tools) != 1 || requests[0].Tools[0].Name != "read" {
		t.Fatalf("tools = %+v, want only read", requests[0].Tools)
	}
	reply := decodeSend(t, raw)
	if reply.Configuration == nil || strings.Join(reply.Configuration.Tools, ",") != "read" {
		t.Fatalf("response tool binding = %+v, want [read]", reply.Configuration)
	}
}

func TestSendRejectsToolOutsidePersona(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "should not get here."})
	path, catalog := openTestPersonas(t)
	publishTestPersona(t, catalog, persona.Persona{ID: "narrow", Name: "Narrow", Prompt: "read-only."}, 0)
	configPath, configurationValue, _, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1", Persona: "narrow",
		Components: []configuration.Component{{Kind: "tool", ID: "bash"}},
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = configPath
		cfg.PersonasPath = path
	}, nil)

	body := configurationBody(t, "out of bounds", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("status code %d, want 400: %s", response.StatusCode, raw)
	}
	if !strings.Contains(string(raw), "bash") || !strings.Contains(string(raw), "narrow") {
		t.Fatalf("the 400 text does not identify the tool or persona: %s", raw)
	}
	if len(fake.requests()) != 0 {
		t.Fatal("an out-of-bounds tool should not call the model")
	}
}

func TestSendRejectsConflictingPersonaComponents(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "should not get here."})
	path, catalog := openTestPersonas(t)
	publishTestPersona(t, catalog, persona.Persona{ID: "one", Name: "One", Prompt: "one."}, 0)
	publishTestPersona(t, catalog, persona.Persona{ID: "two", Name: "Two", Prompt: "two."}, 0)
	configPath, configurationValue, _, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1", Persona: "one",
		Components: []configuration.Component{
			{Kind: "persona", ID: "one", Version: "1"},
			{Kind: "persona", ID: "two", Version: "1"},
		},
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = configPath
		cfg.PersonasPath = path
	}, nil)

	body := configurationBody(t, "conflict", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("status code %d, want 400: %s", response.StatusCode, raw)
	}
	if !strings.Contains(string(raw), "persona") {
		t.Fatalf("the 400 text does not explain the persona component conflict: %s", raw)
	}
}

func TestSendReloadsPersonasPublishedAfterStart(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "the new revision ran."})
	path, catalog := openTestPersonas(t)
	publishTestPersona(t, catalog, persona.Persona{ID: "live", Name: "Live", Prompt: "first version prompt"}, 0)
	configPath, configurationValue, _, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1", Persona: "live",
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = configPath
		cfg.PersonasPath = path
	}, nil)

	writer, err := persona.Open(path)
	if err != nil {
		t.Fatalf("open persona catalog on the publishing side: %v", err)
	}
	if _, err := writer.PublishPersona(persona.Persona{ID: "live", Name: "Live", Prompt: "second version prompt"}, 1); err != nil {
		t.Fatalf("publish the new persona revision: %v", err)
	}

	body := configurationBody(t, "use the latest revision", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	requests := fake.requests()
	if len(requests) != 1 {
		t.Fatalf("model was called %d times, want 1", len(requests))
	}
	if !strings.Contains(requests[0].System, "second version prompt") {
		t.Fatalf("send did not reload the persona catalog before sending:\n%s", requests[0].System)
	}
	reply := decodeSend(t, raw)
	if reply.Configuration == nil || reply.Configuration.PersonaRevision != 2 {
		t.Fatalf("bound persona revision = %+v, want revision 2", reply.Configuration)
	}
}

func TestSendBrokenPersonaFileIs500(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "should not get here."})
	path, catalog := openTestPersonas(t)
	publishTestPersona(t, catalog, persona.Persona{ID: "live", Name: "Live", Prompt: "prompt"}, 0)
	configPath, configurationValue, _, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1", Persona: "live",
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = configPath
		cfg.PersonasPath = path
	}, nil)

	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatalf("write a corrupt persona catalog: %v", err)
	}
	body := configurationBody(t, "corrupt catalog", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status code %d, want 500: %s", response.StatusCode, raw)
	}
	if !strings.Contains(string(raw), "persona catalog") {
		t.Fatalf("the 500 text does not say the persona catalog failed: %s", raw)
	}
	if len(fake.requests()) != 0 {
		t.Fatal("a persona catalog reload failure should not call the model")
	}
}

func TestSubagentPersonaCannotWidenParentTools(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-sub", Name: "subagent",
			Arguments: `{"prompt":"run a command","persona":"wide"}`,
		}}},
		modelserver.ChatResponse{Text: "wrapping up."},
	)
	path, catalog := openTestPersonas(t)
	parentSkill := publishTestSkill(t, catalog, persona.Skill{
		ID: "parent-tools", Name: "Parent tools", Instructions: "read and delegate", Tools: []string{"read", "subagent"},
	})
	wideSkill := publishTestSkill(t, catalog, persona.Skill{
		ID: "wide-tools", Name: "Wide tools", Instructions: "run commands", Tools: []string{"bash"},
	})
	publishTestPersona(t, catalog, persona.Persona{
		ID: "parent", Name: "Parent", Prompt: "parent persona",
		Skills: []persona.SkillRef{{ID: parentSkill.ID, Revision: parentSkill.Revision}},
	}, 0)
	publishTestPersona(t, catalog, persona.Persona{
		ID: "wide", Name: "Wide", Prompt: "wide persona",
		Skills: []persona.SkillRef{{ID: wideSkill.ID, Revision: wideSkill.Revision}},
	}, 0)
	configPath, configurationValue, _, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1", Persona: "parent",
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = configPath
		cfg.PersonasPath = path
	}, nil)

	body := configurationBody(t, "spawn a subagent", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if len(reply.Executions) != 1 {
		t.Fatalf("executions = %+v", reply.Executions)
	}
	execution := reply.Executions[0]
	if execution.Tool != "subagent" || execution.Exit == 0 || !strings.Contains(execution.Output, "outside the parent's scope") {
		t.Fatalf("out-of-bounds subagent result = %+v", execution)
	}
	if requests := fake.requests(); len(requests) != 2 {
		t.Fatalf("model called %d times; the subagent should not run", len(requests))
	}
	events := f.files(t).Events
	for _, event := range events {
		if event.Type == "spawn" {
			t.Fatalf("an out-of-bounds subagent should not write a spawn event: %+v", event)
		}
	}
}
