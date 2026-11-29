package fuzz

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"testing"

	configurationB "reassay/internal/alt/kernel/configuration"
	secretB "reassay/internal/alt/kernel/secret"
	accessA "reassay/internal/kernel/access"
	configurationA "reassay/internal/kernel/configuration"
	journalA "reassay/internal/kernel/journal"
)

func baseARevision() configurationA.RevisionInput {
	return configurationA.RevisionInput{Provider: configurationA.ProviderSettings{Provider: "mock"}, Tools: configurationA.ToolPolicy{}}
}

func baseBRevision() configurationB.RevisionInput {
	return configurationB.RevisionInput{Provider: configurationB.ProviderSettings{Provider: "mock"}, Tools: configurationB.ToolPolicy{}}
}

func floatPointer(value float64) *float64 { return &value }
func intPointer(value int) *int           { return &value }

func decodeBRevision(data []byte) (configurationB.RevisionInput, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return configurationB.RevisionInput{}, fmt.Errorf("object required")
	}
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.DisallowUnknownFields()
	var input configurationB.RevisionInput
	if err := decoder.Decode(&input); err != nil {
		return configurationB.RevisionInput{}, err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return configurationB.RevisionInput{}, fmt.Errorf("trailing value")
	}
	return input, nil
}

func FuzzConfigurationRevision(f *testing.F) {
	seeds := []string{
		`{"provider":{"provider":"mock"},"tools":{}}`,
		`{"provider":{"provider":"openai","base_url":"https://api.openai.com/v1","model":"gpt","api_key_env":"OPENAI_KEY"},"tools":{"allow_workspace_tools":true,"max_tool_rounds":1}}`,
		`{"provider":{"provider":"mock"},"tools":{"max_tool_rounds":17}}`,
		`{"provider":{"provider":"mock"},"tools":{},"extensions":{"api_key":"secret"}}`,
		`{"provider":{"provider":"mock"},"tools":{},"extensions":{"mode":"sk-secret"}}`,
		`{"provider":{"provider":"mock"},"tools":{}} {}`,
		`{"provider":{"provider":"mock"},"tools":{},"unknown":1}`,
		`{"provider":{"provider":"mock","temperature":NaN},"tools":{}}`,
		`null`, `[]`, `{`, `{"provider":null,"tools":null}`,
	}
	for _, seed := range seeds {
		f.Add([]byte(seed))
	}
	backends := []*fuzzBackend{newFuzzBackend(f, "A"), newFuzzBackend(f, "B")}
	missing := "/api/configurations/cfg_00000000000000000000000000000000/revisions"
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 32<<10 {
			return
		}
		before := backends[0].journalSize(t)
		response := backends[0].authorized(t, http.MethodPost, missing, data)
		if response.status != http.StatusBadRequest && response.status != http.StatusNotFound {
			assertFuzzErrorSafe(t, backends[0], response)
			t.Fatalf("A configuration validation status %d", response.status)
		}
		if response.status == http.StatusBadRequest {
			assertFuzzErrorSafe(t, backends[0], response)
		}
		if after := backends[0].journalSize(t); after != before {
			t.Fatalf("A mutated journal on rejected configuration: %d -> %d", before, after)
		}
		input, err := decodeBRevision(data)
		if err == nil {
			normalized, err := configurationB.ValidateRevisionInput(input)
			if err == nil {
				if _, err := json.Marshal(normalized); err != nil {
					t.Fatalf("B normalized revision cannot be encoded: %v", err)
				}
			}
		}
	})
}

func TestConfigurationTypedValidation(t *testing.T) {
	store, err := journalA.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("close A store: %v", err)
		}
	})
	service, err := configurationA.New(store)
	if err != nil {
		t.Fatal(err)
	}
	caller := accessA.Owner("configuration-test")
	cases := []struct {
		name  string
		build func() configurationA.RevisionInput
		valid bool
	}{
		{"mock", baseARevision, true},
		{"provider_unknown", func() configurationA.RevisionInput { in := baseARevision(); in.Provider.Provider = "other"; return in }, false},
		{"openai_missing_model", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Provider = configurationA.ProviderSettings{Provider: "openai", BaseURL: "https://api.openai.com/v1", APIKeyEnv: "KEY"}
			return in
		}, false},
		{"openai_valid", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Provider = configurationA.ProviderSettings{Provider: "openai", BaseURL: "https://api.openai.com/v1", Model: "gpt", APIKeyEnv: "KEY"}
			return in
		}, true},
		{"remote_http", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Provider.BaseURL = "http://evil.example/v1"
			return in
		}, false},
		{"loopback_http", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Provider.BaseURL = "http://127.0.0.1:8787/v1"
			return in
		}, true},
		{"url_userinfo", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Provider.BaseURL = "https://user:pass@api.openai.com/v1"
			return in
		}, false},
		{"url_query", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Provider.BaseURL = "https://api.openai.com/v1?q=1"
			return in
		}, false},
		{"temperature_nan", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Provider.Temperature = floatPointer(math.NaN())
			return in
		}, false},
		{"temperature_inf", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Provider.Temperature = floatPointer(math.Inf(1))
			return in
		}, false},
		{"temperature_low", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Provider.Temperature = floatPointer(-0.1)
			return in
		}, false},
		{"temperature_high", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Provider.Temperature = floatPointer(2.1)
			return in
		}, false},
		{"temperature_valid", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Provider.Temperature = floatPointer(2)
			return in
		}, true},
		{"tokens_zero", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Provider.MaxTokens = intPointer(0)
			return in
		}, false},
		{"tokens_high", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Provider.MaxTokens = intPointer(1000001)
			return in
		}, false},
		{"tokens_valid", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Provider.MaxTokens = intPointer(1000000)
			return in
		}, true},
		{"tools_allow_zero", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Tools.AllowWorkspaceTools = true
			return in
		}, false},
		{"tools_high", func() configurationA.RevisionInput { in := baseARevision(); in.Tools.MaxToolRounds = 17; return in }, false},
		{"tools_valid", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Tools.AllowWorkspaceTools = true
			in.Tools.MaxToolRounds = 1
			return in
		}, true},
		{"extension_empty_key", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Extensions = map[string]string{"": "x"}
			return in
		}, false},
		{"extension_credential_key", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Extensions = map[string]string{"monkey": "x"}
			return in
		}, false},
		{"extension_credential_value", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Extensions = map[string]string{"mode": "sk-secret"}
			return in
		}, false},
		{"extension_value_limit", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Extensions = map[string]string{"mode": strings.Repeat("x", 4097)}
			return in
		}, false},
		{"extension_valid", func() configurationA.RevisionInput {
			in := baseARevision()
			in.Extensions = map[string]string{"mode": strings.Repeat("x", 4096)}
			return in
		}, true},
	}
	for index, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			before, err := service.List(context.Background(), caller)
			if err != nil {
				t.Fatal(err)
			}
			created, err := service.Create(context.Background(), caller, fmt.Sprintf("case-%d", index), test.build())
			if test.valid {
				if err != nil || created.ID == "" || len(created.Revisions) != 1 {
					t.Fatalf("valid revision rejected: %v", err)
				}
			} else {
				if err == nil {
					t.Fatal("invalid revision accepted")
				}
				after, listErr := service.List(context.Background(), caller)
				if listErr != nil || len(after) != len(before) {
					t.Fatalf("rejected revision changed state: %v", listErr)
				}
			}
		})
	}
}

func TestConfigurationBValidation(t *testing.T) {
	cases := []struct {
		name  string
		build func() configurationB.RevisionInput
		valid bool
	}{
		{"mock", baseBRevision, true},
		{"mock_secret", func() configurationB.RevisionInput {
			in := baseBRevision()
			in.Provider.SecretRef = secretB.SecretRef{Name: "main", Key: "api_key"}
			return in
		}, false},
		{"openai_valid", func() configurationB.RevisionInput {
			in := baseBRevision()
			in.Provider = configurationB.ProviderSettings{Provider: "openai", BaseURL: "https://api.openai.com/v1", Model: "gpt", APIKeyEnv: "KEY"}
			return in
		}, true},
		{"secret_ref_valid", func() configurationB.RevisionInput {
			in := baseBRevision()
			in.Provider = configurationB.ProviderSettings{Provider: "openai", BaseURL: "https://api.openai.com/v1", Model: "gpt", SecretRef: secretB.SecretRef{Name: "main", Key: "api_key"}}
			return in
		}, true},
		{"temperature_nan", func() configurationB.RevisionInput {
			in := baseBRevision()
			in.Provider.Temperature = floatPointer(math.NaN())
			return in
		}, false},
		{"temperature_inf", func() configurationB.RevisionInput {
			in := baseBRevision()
			in.Provider.Temperature = floatPointer(math.Inf(-1))
			return in
		}, false},
		{"tools_allow_zero", func() configurationB.RevisionInput {
			in := baseBRevision()
			in.Tools.AllowWorkspaceTools = true
			return in
		}, false},
		{"registered_atom_unknown", func() configurationB.RevisionInput {
			in := baseBRevision()
			in.Tools.RegisteredAtoms = []string{"shell"}
			return in
		}, false},
		{"registered_atom_valid", func() configurationB.RevisionInput {
			in := baseBRevision()
			in.Tools.RegisteredAtoms = []string{"splice", "splice"}
			return in
		}, true},
		{"extension_credential", func() configurationB.RevisionInput {
			in := baseBRevision()
			in.Extensions = map[string]string{"api_token": "x"}
			return in
		}, false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			normalized, err := configurationB.ValidateRevisionInput(test.build())
			if test.valid && err != nil {
				t.Fatalf("valid revision rejected: %v", err)
			}
			if !test.valid && err == nil {
				t.Fatal("invalid revision accepted")
			}
			if test.valid && normalized.Provider.Provider == "" {
				t.Fatal("normalization erased provider")
			}
		})
	}
}

func TestConfigurationWorkflowValidation(t *testing.T) {
	casesA := []struct {
		name     string
		workflow configurationA.Workflow
		valid    bool
	}{
		{"empty", configurationA.Workflow{}, false},
		{"valid", configurationA.Workflow{Nodes: []configurationA.WorkflowNode{{ID: "a", Kind: "read"}, {ID: "b", Kind: "write", DependsOn: []string{"a"}}}}, true},
		{"duplicate", configurationA.Workflow{Nodes: []configurationA.WorkflowNode{{ID: "a", Kind: "read"}, {ID: "a", Kind: "write"}}}, false},
		{"unknown_dependency", configurationA.Workflow{Nodes: []configurationA.WorkflowNode{{ID: "a", Kind: "read", DependsOn: []string{"b"}}}}, false},
		{"cycle", configurationA.Workflow{Nodes: []configurationA.WorkflowNode{{ID: "a", Kind: "read", DependsOn: []string{"b"}}, {ID: "b", Kind: "read", DependsOn: []string{"a"}}}}, false},
		{"host_call", configurationA.Workflow{Nodes: []configurationA.WorkflowNode{{ID: "a", Kind: "host_call"}}}, false},
		{"mediated", configurationA.Workflow{Nodes: []configurationA.WorkflowNode{{ID: "a", Kind: "host_call", Mediated: true}}}, true},
	}
	for _, test := range casesA {
		t.Run("A_"+test.name, func(t *testing.T) {
			input := baseARevision()
			input.Workflow = &test.workflow
			err := configurationA.ValidateWorkflow(test.workflow)
			if (err == nil) != test.valid {
				t.Fatalf("A workflow valid=%v err=%v", test.valid, err)
			}
			_ = input
		})
	}
	casesB := []struct {
		name     string
		workflow configurationB.WorkflowSpec
		valid    bool
	}{
		{"empty", configurationB.WorkflowSpec{}, true},
		{"valid", configurationB.WorkflowSpec{Language: "declarative", Nodes: []configurationB.WorkflowNode{{ID: "step_a", Kind: "await_tape_read", Primitive: "tape.read"}}}, true},
		{"cycle", configurationB.WorkflowSpec{Language: "declarative", Nodes: []configurationB.WorkflowNode{{ID: "step_a", Kind: "await_tape_read", Primitive: "tape.read", DependsOn: []string{"step_b"}}, {ID: "step_b", Kind: "await_tape_read", Primitive: "tape.read", DependsOn: []string{"step_a"}}}}, false},
		{"host_call", configurationB.WorkflowSpec{Language: "ts.async", Source: "fetch('https://evil.example')"}, false},
		{"eval", configurationB.WorkflowSpec{Language: "py.async", Source: "eval('rm -rf /')"}, false},
		{"primitive", configurationB.WorkflowSpec{Language: "declarative", Nodes: []configurationB.WorkflowNode{{ID: "step_a", Kind: "await_fs_exec", Primitive: "shell"}}}, false},
	}
	for _, test := range casesB {
		t.Run("B_"+test.name, func(t *testing.T) {
			_, err := configurationB.ValidateWorkflow(test.workflow)
			if (err == nil) != test.valid {
				t.Fatalf("B workflow valid=%v err=%v", test.valid, err)
			}
		})
	}
}

func TestConfigurationJSONSeeds(t *testing.T) {
	backend := newFuzzBackend(t, "A")
	missing := "/api/configurations/cfg_00000000000000000000000000000000/revisions"
	for _, body := range []string{`{"provider":{"provider":"mock"},"tools":{}}`, `{"provider":{"provider":"mock"},"tools":{"max_tool_rounds":17}}`, `{"provider":{"provider":"mock"},"tools":{}} {}`, `{"provider":{"provider":"mock"},"tools":{},"unknown":1}`} {
		t.Run(body, func(t *testing.T) {
			response := backend.authorized(t, http.MethodPost, missing, []byte(body))
			if response.status != http.StatusBadRequest && response.status != http.StatusNotFound {
				t.Fatalf("unexpected status %d: %s", response.status, response.body)
			}
			if response.status == http.StatusBadRequest {
				assertFuzzErrorSafe(t, backend, response)
			}
		})
	}
}
