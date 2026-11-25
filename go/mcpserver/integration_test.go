package mcpserver_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"reassay/configuration"
	"reassay/executor"
	"reassay/llm"
	"reassay/mcpserver"
	"reassay/modelserver"
	"reassay/store"
	"reassay/world"
)

type integrationVendorRequest struct {
	Model    string `json:"model"`
	Messages []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
	Tools []struct {
		Type     string `json:"type"`
		Function struct {
			Name string `json:"name"`
		} `json:"function"`
	} `json:"tools"`
	ContextDigest string `json:"-"`
}

type integrationVendor struct {
	srv      *httptest.Server
	mu       sync.Mutex
	hits     int
	requests []integrationVendorRequest
}

func newIntegrationVendor(t *testing.T) *integrationVendor {
	t.Helper()
	vendor := &integrationVendor{}
	vendor.srv = httptest.NewServer(http.HandlerFunc(vendor.handle))
	t.Cleanup(vendor.srv.Close)
	return vendor
}

func (v *integrationVendor) handle(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var request integrationVendorRequest
	if err := json.Unmarshal(raw, &request); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	request.ContextDigest = integrationContextDigest(request)

	v.mu.Lock()
	index := v.hits
	v.hits++
	v.requests = append(v.requests, request)
	v.mu.Unlock()

	var reply any
	if index == 0 {
		reply = map[string]any{
			"id":    "vendor-1",
			"model": "fake-1",
			"choices": []any{map[string]any{
				"message": map[string]any{
					"role":    "assistant",
					"content": "",
					"tool_calls": []any{map[string]any{
						"id":   "call-bash",
						"type": "function",
						"function": map[string]any{
							"name":      "bash",
							"arguments": `{"command":"echo two > a.txt"}`,
						},
					}},
				},
				"finish_reason": "tool_calls",
			}},
			"usage": map[string]any{"prompt_tokens": 10, "completion_tokens": 5},
		}
	} else {
		reply = map[string]any{
			"id":    "vendor-2",
			"model": "fake-1",
			"choices": []any{map[string]any{
				"message": map[string]any{
					"role":    "assistant",
					"content": "fixed.",
				},
				"finish_reason": "stop",
			}},
			"usage": map[string]any{"prompt_tokens": 12, "completion_tokens": 6},
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(reply)
}

func (v *integrationVendor) recorded() []integrationVendorRequest {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]integrationVendorRequest(nil), v.requests...)
}

func integrationContextDigest(request integrationVendorRequest) string {
	for _, message := range request.Messages {
		if message.Role != "system" {
			continue
		}
		sum := sha256.Sum256([]byte(message.Content))
		return hex.EncodeToString(sum[:])
	}
	return ""
}

func integrationHexDigest(value string) bool {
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

type integrationSendReply struct {
	Session       string `json:"session"`
	Text          string `json:"text"`
	Steps         int    `json:"steps"`
	Stopped       string `json:"stopped"`
	Records       int    `json:"records"`
	ContextDigest string `json:"context_digest"`
	Executions    []struct {
		Tool      string           `json:"tool"`
		Denied    bool             `json:"denied"`
		Operation *store.Operation `json:"operation"`
	} `json:"executions"`
	Configuration *struct {
		ID       string `json:"id"`
		Revision int64  `json:"revision"`
		Digest   string `json:"digest"`
	} `json:"configuration"`
}

func TestIntegrationMCPServerThroughRealModelServer(t *testing.T) {
	vendor := newIntegrationVendor(t)

	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatalf("create file: %v", err)
	}

	configPath := filepath.Join(t.TempDir(), "configurations.json")
	configStore, err := configuration.Open(configPath)
	if err != nil {
		t.Fatalf("open config store: %v", err)
	}
	configurationValue, revisionValue, err := configStore.Create("integration configuration", configuration.Revision{
		Provider:   vendor.srv.URL,
		Model:      "fake-1",
		Components: []configuration.Component{{Kind: "tool", ID: "bash"}},
		Budget:     configuration.Budget{MaxSteps: 2},
		Params:     configuration.Params{MaxOutput: 128},
	})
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

	modelRoot := t.TempDir()
	modelServer, err := modelserver.New(modelserver.Config{
		Root:               modelRoot,
		ConfigurationsPath: configPath,
		Client: &llm.Client{
			HTTP: vendor.srv.Client(),
			Key:  func(string) (string, error) { return "sk-test", nil },
		},
		Seats: 2,
	})
	if err != nil {
		t.Fatalf("start modelserver: %v", err)
	}
	defer modelServer.Close()
	modelFront := httptest.NewServer(modelServer.Handler())
	defer modelFront.Close()

	dbPath := filepath.Join(t.TempDir(), "sessions.db")
	setupStore, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open session store: %v", err)
	}
	session, err := setupStore.Create(root, vendor.srv.URL, "fake-1")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	sessionID := session.ID()
	if err := setupStore.Close(); err != nil {
		t.Fatalf("close session store: %v", err)
	}

	worldExecutor, err := executor.Open(executor.Config{Root: root})
	if err != nil {
		t.Fatalf("start executor: %v", err)
	}
	server, err := mcpserver.New(mcpserver.Config{
		Root:               root,
		DB:                 dbPath,
		ConfigurationsPath: configPath,
		ModelURL:           modelFront.URL,
		ModelToken:         modelServer.Token(),
		Executor:           worldExecutor,
	})
	if err != nil {
		t.Fatalf("start mcpserver: %v", err)
	}
	defer server.Close()
	front := httptest.NewServer(server.Handler())
	defer front.Close()

	body, err := json.Marshal(map[string]any{
		"prompt": "use bash to change a.txt to two",
		"configuration": map[string]any{
			"id":       configurationValue.ID,
			"revision": revisionValue.Revision,
			"digest":   digest,
		},
	})
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	request, err := http.NewRequest(http.MethodPost, front.URL+"/v1/sessions/"+sessionID+"/send", strings.NewReader(string(body)))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	request.Header.Set("Authorization", "Bearer "+server.Token())
	request.Header.Set("Content-Type", "application/json")
	response, err := front.Client().Do(request)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	raw, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	var reply integrationSendReply
	if err := json.Unmarshal(raw, &reply); err != nil {
		t.Fatalf("cannot decode the response: %v (%s)", err, raw)
	}
	if reply.Session != sessionID {
		t.Fatalf("session = %q, want %q", reply.Session, sessionID)
	}

	if reply.Stopped != "done" || reply.Steps != 2 {
		t.Fatalf("stopped=%q steps=%d", reply.Stopped, reply.Steps)
	}
	if len(reply.Executions) != 1 || reply.Executions[0].Tool != "bash" || reply.Executions[0].Denied {
		t.Fatalf("executions = %+v", reply.Executions)
	}
	if reply.Executions[0].Operation == nil {
		t.Fatal("the execution did not carry an operation")
	}
	if reply.Configuration == nil {
		t.Fatal("the response did not include the configuration binding")
	}
	if reply.Configuration.ID != configurationValue.ID ||
		reply.Configuration.Revision != revisionValue.Revision ||
		reply.Configuration.Digest != digest {
		t.Fatalf("binding in the response = %+v", reply.Configuration)
	}
	if !integrationHexDigest(reply.ContextDigest) {
		t.Fatalf("context_digest is not 64 lowercase hex characters: %q", reply.ContextDigest)
	}
	if reply.Records != 1 {
		t.Fatalf("records = %d, want 1", reply.Records)
	}

	content, err := os.ReadFile(filepath.Join(root, "a.txt"))
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if string(content) != "two\n" {
		t.Fatalf("a.txt = %q, want two\\n", content)
	}

	chain, err := world.OpenChain(filepath.Join(root, world.StateDir))
	if err != nil {
		t.Fatalf("open chain: %v", err)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatalf("read chain: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("chain has %d records, want 1", len(records))
	}

	reloadedStore, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("reopen session store: %v", err)
	}
	reloaded, err := reloadedStore.Load(sessionID)
	if err != nil {
		reloadedStore.Close()
		t.Fatalf("reload session: %v", err)
	}
	if err := reloadedStore.Close(); err != nil {
		t.Fatalf("close the reopened session store: %v", err)
	}
	var contextEvents []store.Event
	for _, event := range reloaded.Events {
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
		if !integrationHexDigest(event.ContextDigest) {
			t.Fatalf("digest of context event %d = %q", index, event.ContextDigest)
		}
	}

	requests := vendor.recorded()
	if len(requests) != 2 {
		t.Fatalf("vendor was called %d times, want 2", len(requests))
	}
	for index, request := range requests {
		if request.Model != "fake-1" {
			t.Fatalf("model of vendor request %d = %q", index, request.Model)
		}
		if len(request.Tools) != 1 || request.Tools[0].Function.Name != "bash" {
			t.Fatalf("tools of vendor request %d = %+v, want only bash", index, request.Tools)
		}
		if !integrationHexDigest(request.ContextDigest) {
			t.Fatalf("context_digest of vendor request %d = %q", index, request.ContextDigest)
		}
		if request.ContextDigest != contextEvents[index].ContextDigest {
			t.Fatalf("digest %q of vendor request %d does not match context event %q", request.ContextDigest, index, contextEvents[index].ContextDigest)
		}
	}
	if reply.ContextDigest != contextEvents[len(contextEvents)-1].ContextDigest {
		t.Fatal("the response context_digest does not match the last context event")
	}

	usageRaw, err := os.ReadFile(filepath.Join(modelRoot, "usage.jsonl"))
	if err != nil {
		t.Fatalf("read modelserver ledger: %v", err)
	}
	usageLines := strings.Split(strings.TrimSpace(string(usageRaw)), "\n")
	if len(usageLines) != 2 {
		t.Fatalf("modelserver ledger has %d lines, want 2", len(usageLines))
	}
	for index, line := range usageLines {
		var entry modelserver.UsageLine
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("cannot decode ledger line %d: %v", index, err)
		}
		if entry.Configuration != configurationValue.ID ||
			entry.ConfigurationRevision != revisionValue.Revision ||
			entry.ConfigurationDigest != digest {
			t.Fatalf("configuration of ledger line %d = %+v", index, entry)
		}
		if entry.ContextDigest != requests[index].ContextDigest {
			t.Fatalf("digest %q of ledger line %d does not match the vendor request %q", entry.ContextDigest, index, requests[index].ContextDigest)
		}
	}

	catalogBody, err := json.Marshal(map[string]any{
		"configuration": map[string]any{
			"id":       configurationValue.ID,
			"revision": revisionValue.Revision,
			"digest":   digest,
		},
		"tools": []any{
			map[string]any{"name": "bash", "description": "shell", "parameters": map[string]any{"type": "object"}},
			map[string]any{"name": "read", "description": "read", "parameters": map[string]any{"type": "object"}},
		},
	})
	if err != nil {
		t.Fatalf("build catalog request: %v", err)
	}
	catalogRequest, err := http.NewRequest(http.MethodPost, modelFront.URL+"/v1/catalog", strings.NewReader(string(catalogBody)))
	if err != nil {
		t.Fatalf("create catalog request: %v", err)
	}
	catalogRequest.Header.Set("Authorization", "Bearer "+modelServer.Token())
	catalogRequest.Header.Set("Content-Type", "application/json")
	catalogHTTPResponse, err := modelFront.Client().Do(catalogRequest)
	if err != nil {
		t.Fatalf("send catalog request: %v", err)
	}
	catalogRaw, err := io.ReadAll(catalogHTTPResponse.Body)
	catalogHTTPResponse.Body.Close()
	if err != nil {
		t.Fatalf("read catalog response: %v", err)
	}
	if catalogHTTPResponse.StatusCode != http.StatusOK {
		t.Fatalf("catalog status code %d: %s", catalogHTTPResponse.StatusCode, catalogRaw)
	}
	var catalog struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
		Configuration *struct {
			ID       string `json:"id"`
			Revision int64  `json:"revision"`
			Digest   string `json:"digest"`
		} `json:"configuration"`
	}
	if err := json.Unmarshal(catalogRaw, &catalog); err != nil {
		t.Fatalf("cannot decode the catalog response: %v (%s)", err, catalogRaw)
	}
	if len(catalog.Tools) != 1 || catalog.Tools[0].Name != "bash" {
		t.Fatalf("catalog tools = %+v, want only bash", catalog.Tools)
	}
	if catalog.Configuration == nil ||
		catalog.Configuration.ID != configurationValue.ID ||
		catalog.Configuration.Revision != revisionValue.Revision ||
		catalog.Configuration.Digest != digest {
		t.Fatalf("catalog binding = %+v", catalog.Configuration)
	}
}
