package mcpserver_test

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"reassay/configuration"
	"reassay/mcpserver"
	"reassay/modelserver"
	"reassay/store"
)

func seedConfiguration(t *testing.T, revision configuration.Revision) (string, configuration.Configuration, configuration.Revision, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "configurations.json")
	configStore, err := configuration.Open(path)
	if err != nil {
		t.Fatalf("open config store: %v", err)
	}
	configurationValue, revisionValue, err := configStore.Create("test configuration", revision)
	if err != nil {
		t.Fatalf("create configuration: %v", err)
	}
	digest, err := configuration.Digest(revisionValue)
	if err != nil {
		t.Fatalf("compute configuration digest: %v", err)
	}
	if err := configStore.Close(); err != nil {
		t.Fatalf("close config store: %v", err)
	}
	return path, configurationValue, revisionValue, digest
}

func configurationBody(t *testing.T, prompt, provider, model, id string, revision int64, digest string) string {
	t.Helper()
	payload := map[string]any{
		"prompt": prompt,
		"configuration": map[string]any{
			"id": id, "revision": revision,
		},
	}
	if provider != "" {
		payload["provider"] = provider
	}
	if model != "" {
		payload["model"] = model
	}
	if digest != "" {
		payload["configuration"].(map[string]any)["digest"] = digest
	}
	raw, _ := json.Marshal(payload)
	return string(raw)
}

func hexDigest(value string) bool {
	if len(value) != 64 {
		return false
	}
	for _, r := range value {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

func TestSendUsesConfigurationBinding(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-bash", Name: "bash", Arguments: `{"command":"echo hi"}`,
		}}},
		modelserver.ChatResponse{Text: "done."},
	)
	path, configurationValue, revisionValue, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1",
		Components: []configuration.Component{{Kind: "tool", ID: "bash"}},
		Budget:     configuration.Budget{MaxSteps: 3},
		Params:     configuration.Params{MaxOutput: 128, Temperature: 0.4},
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = path
	}, nil)

	body := configurationBody(t, "bash only", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if reply.Stopped != "done" || reply.Steps != 2 {
		t.Fatalf("stopped=%q steps=%d", reply.Stopped, reply.Steps)
	}
	if reply.Configuration == nil {
		t.Fatalf("the response did not include the configuration binding: %s", raw)
	}
	if reply.Configuration.ID != configurationValue.ID || reply.Configuration.Revision != revisionValue.Revision || reply.Configuration.Digest != digest {
		t.Fatalf("binding in the response = %+v", reply.Configuration)
	}
	if !hexDigest(reply.ContextDigest) {
		t.Fatalf("context_digest is not 64 lowercase hex characters: %q", reply.ContextDigest)
	}
	if reply.Capability == "" {
		t.Fatal("the response did not include the capability digest")
	}
	if len(reply.Executions) != 1 || reply.Executions[0].Denied {
		t.Fatalf("executions = %+v", reply.Executions)
	}
	if reply.Executions[0].Operation == nil || reply.Executions[0].Operation.Kind != "execute" {
		t.Fatalf("the execution did not carry an operation: %+v", reply.Executions[0])
	}

	requests := fake.requests()
	if len(requests) != 2 {
		t.Fatalf("model was called %d times, want 2", len(requests))
	}
	for index, request := range requests {
		if request.Configuration == nil {
			t.Fatalf("model call %d did not include configuration", index)
		}
		if request.Configuration.ID != configurationValue.ID ||
			request.Configuration.Revision != revisionValue.Revision ||
			request.Configuration.Digest != digest {
			t.Fatalf("configuration of model call %d = %+v", index, request.Configuration)
		}
		if request.Provider != "fake" || request.Model != "fake-1" {
			t.Fatalf("model call %d did not fill provider/model from the configuration: %+v", index, request)
		}
		if len(request.Tools) != 1 || request.Tools[0].Name != "bash" {
			t.Fatalf("tools of model call %d = %+v, want only bash", index, request.Tools)
		}
		if request.MaxTokens != 128 {
			t.Fatalf("max_tokens of model call %d = %d", index, request.MaxTokens)
		}
		if request.Temperature == nil || *request.Temperature != 0.4 {
			t.Fatalf("temperature of model call %d = %v", index, request.Temperature)
		}
		if !hexDigest(request.ContextDigest) {
			t.Fatalf("context_digest of model call %d = %q", index, request.ContextDigest)
		}
	}

	session, err := f.store.Load(f.session.ID())
	if err != nil {
		t.Fatalf("reload session: %v", err)
	}
	var contextEvents []store.Event
	for _, event := range session.Events {
		if event.Type == "context" {
			contextEvents = append(contextEvents, event)
		}
	}
	if len(contextEvents) != 2 {
		t.Fatalf("the session has %d context events, want 2", len(contextEvents))
	}
	for index, event := range contextEvents {
		if event.Configuration != configurationValue.ID ||
			event.ConfigurationRevision != revisionValue.Revision ||
			event.ConfigurationDigest != digest {
			t.Fatalf("context event %d = %+v", index, event)
		}
		if !hexDigest(event.ContextDigest) {
			t.Fatalf("digest of context event %d = %q", index, event.ContextDigest)
		}
		if index < len(requests) && event.ContextDigest != requests[index].ContextDigest {
			t.Fatalf("digest %q of context event %d does not match the model request digest %q", event.ContextDigest, index, requests[index].ContextDigest)
		}
	}
	if reply.ContextDigest != contextEvents[len(contextEvents)-1].ContextDigest {
		t.Fatalf("the response context_digest does not match the last context event")
	}
}

func TestSendConfigurationWithoutToolComponents(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "no tools."})
	path, configurationValue, _, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1",
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = path
	}, nil)

	body := configurationBody(t, "say something", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	requests := fake.requests()
	if len(requests) != 1 {
		t.Fatalf("model was called %d times, want 1", len(requests))
	}
	if len(requests[0].Tools) == 0 {
		t.Fatalf("with no persona/skill/tool components all tools should be allowed, but the list is empty")
	}
}

func TestSendConfigurationReloadsRevisionPublishedAfterStart(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "the new revision is done."})
	path, configurationValue, _, _ := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1",
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = path
	}, nil)

	publisher, err := configuration.Open(path)
	if err != nil {
		t.Fatalf("open second config store: %v", err)
	}
	t.Cleanup(func() {
		if err := publisher.Close(); err != nil {
			t.Errorf("close second config store: %v", err)
		}
	})
	_, published, err := publisher.Publish(configurationValue.ID, 1, "test configuration", configuration.Revision{
		Provider: "fake", Model: "fake-2",
	})
	if err != nil {
		t.Fatalf("publish revision 2: %v", err)
	}
	digest, err := configuration.Digest(published)
	if err != nil {
		t.Fatalf("compute configuration digest: %v", err)
	}

	body := configurationBody(t, "use the new revision", "", "", configurationValue.ID, 2, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if reply.Configuration == nil || reply.Configuration.ID != configurationValue.ID ||
		reply.Configuration.Revision != 2 || reply.Configuration.Digest != digest {
		t.Fatalf("binding in the response = %+v, want revision 2", reply.Configuration)
	}
	requests := fake.requests()
	if len(requests) != 1 {
		t.Fatalf("model was called %d times, want 1", len(requests))
	}
	if requests[0].Configuration == nil || requests[0].Configuration.Revision != 2 {
		t.Fatalf("the model request did not include the new revision: %+v", requests[0].Configuration)
	}
	if requests[0].Model != "fake-2" {
		t.Fatalf("model in the model request = %q, want fake-2", requests[0].Model)
	}
}

func TestSendConfigurationErrors(t *testing.T) {
	cases := []struct {
		name       string
		provider   string
		id         string
		revision   int64
		digest     string
		wantStatus int
	}{
		{name: "provider mismatch", provider: "other", id: "CONFIG", revision: 1, wantStatus: http.StatusBadRequest},
		{name: "missing configuration", id: "configuration_missing", revision: 1, wantStatus: http.StatusNotFound},
		{name: "digest mismatch", id: "CONFIG", revision: 1, digest: strings.Repeat("0", 64), wantStatus: http.StatusConflict},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := newFakeModel(t)
			path, configurationValue, revisionValue, digest := seedConfiguration(t, configuration.Revision{
				Provider: "fake", Model: "fake-1",
				Components: []configuration.Component{{Kind: "tool", ID: "bash"}},
			})
			f := newFixtureWith(t, func(cfg *mcpserver.Config) {
				withModel(fake)(cfg)
				cfg.Provider = ""
				cfg.Model = ""
				cfg.ConfigurationsPath = path
			}, nil)
			id := tc.id
			if id == "CONFIG" {
				id = configurationValue.ID
			}
			revision := tc.revision
			if revision == 1 && id == configurationValue.ID {
				revision = revisionValue.Revision
			}
			useDigest := digest
			if tc.digest != "" {
				useDigest = tc.digest
			}
			body := configurationBody(t, "try it", tc.provider, "", id, revision, useDigest)
			response, raw := f.send(t, f.session.ID(), body)
			if response.StatusCode != tc.wantStatus {
				t.Fatalf("status code %d, want %d: %s", response.StatusCode, tc.wantStatus, raw)
			}
			if len(fake.requests()) != 0 {
				t.Fatal("the model should not be called when the configuration is invalid")
			}
		})
	}
}
