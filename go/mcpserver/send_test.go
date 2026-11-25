package mcpserver_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"reassay/mcpserver"
	"reassay/modelserver"
	"reassay/store"
	"reassay/world"
)

type fakeModel struct {
	srv    *httptest.Server
	mu     sync.Mutex
	hits   int
	got    []modelserver.ChatRequest
	rounds []modelserver.ChatResponse
}

func newFakeModel(t *testing.T, rounds ...modelserver.ChatResponse) *fakeModel {
	t.Helper()
	if len(rounds) == 0 {
		rounds = []modelserver.ChatResponse{{Text: "done."}}
	}
	f := &fakeModel{rounds: rounds}
	f.srv = httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeModel) handle(w http.ResponseWriter, r *http.Request) {
	var req modelserver.ChatRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	f.mu.Lock()
	index := f.hits
	f.hits++
	f.got = append(f.got, req)
	if index >= len(f.rounds) {
		index = len(f.rounds) - 1
	}
	reply := f.rounds[index]
	f.mu.Unlock()
	reply.ID = req.ID
	if reply.Usage.Input == 0 && reply.Usage.Output == 0 {
		reply.Usage = modelserver.Usage{Input: 10, Output: 5}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(reply)
}

func (f *fakeModel) url() string { return f.srv.URL }

func (f *fakeModel) requests() []modelserver.ChatRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]modelserver.ChatRequest(nil), f.got...)
}

type sendReply struct {
	Session    string `json:"session"`
	Text       string `json:"text"`
	Steps      int    `json:"steps"`
	Stopped    string `json:"stopped"`
	Records    int    `json:"records"`
	Reads      int    `json:"reads"`
	Executions []struct {
		Call      string           `json:"call"`
		Tool      string           `json:"tool"`
		Exit      int              `json:"exit"`
		FsSeq     int64            `json:"fs_seq"`
		Output    string           `json:"output"`
		Denied    bool             `json:"denied"`
		Operation *store.Operation `json:"operation"`
	} `json:"executions"`
	Usage struct {
		Input  int `json:"input"`
		Output int `json:"output"`
	} `json:"usage"`
	Tps           float64 `json:"tps"`
	TotalTps      float64 `json:"total_tps"`
	Capability    string  `json:"capability"`
	Configuration *struct {
		ID              string   `json:"id"`
		Revision        int64    `json:"revision"`
		Digest          string   `json:"digest"`
		PersonaID       string   `json:"persona_id"`
		PersonaRevision int64    `json:"persona_revision"`
		PersonaDigest   string   `json:"persona_digest"`
		Tools           []string `json:"tools"`
	} `json:"configuration"`
	ContextDigest string `json:"context_digest"`
	Ms            int    `json:"ms"`
}

func withModel(fake *fakeModel) func(*mcpserver.Config) {
	return func(cfg *mcpserver.Config) {
		cfg.ModelURL = fake.url()
		cfg.ModelToken = "model-token"
		cfg.Provider = "fake"
		cfg.Model = "fake-1"
	}
}

func (f *fixture) send(t *testing.T, sessionID, body string) (*http.Response, []byte) {
	t.Helper()
	return f.do(t, http.MethodPost, "/v1/sessions/"+sessionID+"/send", f.server.Token(), strings.NewReader(body))
}

func sendBody(prompt string, maxSteps int) string {
	payload := map[string]any{"prompt": prompt}
	if maxSteps > 0 {
		payload["max_steps"] = maxSteps
	}
	raw, _ := json.Marshal(payload)
	return string(raw)
}

func decodeSend(t *testing.T, raw []byte) sendReply {
	t.Helper()
	var reply sendReply
	if err := json.Unmarshal(raw, &reply); err != nil {
		t.Fatalf("cannot decode the send response: %v (%s)", err, raw)
	}
	return reply
}

func TestSendWritesThroughExecutor(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-01", Name: "bash", Arguments: `{"command":"echo two > a.txt"}`,
		}}},
		modelserver.ChatResponse{Text: "fixed."},
	)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("use bash to change a.txt to two", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if reply.Session != f.session.ID() {
		t.Fatalf("session = %q", reply.Session)
	}
	if reply.Stopped != "done" || reply.Steps != 2 {
		t.Fatalf("stopped=%q steps=%d", reply.Stopped, reply.Steps)
	}
	if reply.Text != "fixed." {
		t.Fatalf("text = %q", reply.Text)
	}
	if reply.Records != 1 {
		t.Fatalf("records = %d, want 1", reply.Records)
	}
	if len(reply.Executions) != 1 || reply.Executions[0].Tool != "bash" || reply.Executions[0].Exit != 0 {
		t.Fatalf("executions = %+v", reply.Executions)
	}
	if reply.Usage.Input == 0 || reply.Usage.Output == 0 {
		t.Fatalf("usage was not recorded: %+v", reply.Usage)
	}

	content, err := os.ReadFile(filepath.Join(f.root, "a.txt"))
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if string(content) != "two\n" {
		t.Fatalf("a.txt = %q, want two\\n", content)
	}

	records := f.records(t)
	if len(records) != 1 {
		t.Fatalf("chain has %d records, want 1", len(records))
	}
	if records[0].Actor != "model" {
		t.Fatalf("chain record actor = %q, want model", records[0].Actor)
	}

	session := f.files(t)
	var tool *store.Event
	for index := range session.Events {
		if session.Events[index].Role == "tool" && session.Events[index].ToolCallID == "call-01" {
			tool = &session.Events[index]
			break
		}
	}
	if tool == nil {
		t.Fatalf("the session has no tool event for call-01: %+v", session.Events)
	}
	if tool.FsSeq != records[0].Seq {
		t.Fatalf("tool.FsSeq = %d, chain record is %d", tool.FsSeq, records[0].Seq)
	}
	if tool.Operation == nil || tool.Operation.Kind != "execute" {
		t.Fatalf("the tool event did not carry an operation: %+v", tool.Operation)
	}

	context := f.derive(t, 0)
	found := false
	for _, change := range context.Changed {
		if change.Path == "a.txt" {
			found = true
		}
	}
	if !found {
		t.Fatalf("the context does not contain a.txt: %+v", context.Changed)
	}

	requests := fake.requests()
	if len(requests) != 2 {
		t.Fatalf("model was called %d times, want 2", len(requests))
	}
	if !strings.Contains(requests[0].System, "use bash to change a.txt to two") {
		t.Fatalf("the system prompt has no goal:\n%s", requests[0].System)
	}
	if requests[0].Messages[len(requests[0].Messages)-1].Text != "use bash to change a.txt to two" {
		t.Fatalf("the last history entry is not this prompt: %+v", requests[0].Messages)
	}
	if len(requests[1].Messages) < 2 || requests[1].Messages[len(requests[1].Messages)-1].Role != "tool" {
		t.Fatalf("the second step did not feed the tool result back: %+v", requests[1].Messages)
	}
}

func TestSendReadIsRecordedOnReaderSide(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-read", Name: "read", Arguments: `{"path":"a.txt"}`,
		}}},
		modelserver.ChatResponse{Text: "checked it."},
	)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("read a.txt first", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if reply.Reads != 1 {
		t.Fatalf("reads = %d, want 1", reply.Reads)
	}
	if reply.Records != 0 {
		t.Fatalf("a read must not write the chain: records = %d", reply.Records)
	}

	if records := f.records(t); len(records) != 0 {
		t.Fatalf("chain has %d records, want 0: %+v", len(records), records)
	}

	session := f.files(t)
	var reads []store.ReadRef
	for _, event := range session.Events {
		if event.Type == "read" && event.Read != nil {
			reads = append(reads, *event.Read)
		}
	}
	if len(reads) != 1 {
		t.Fatalf("the session has %d read records, want 1", len(reads))
	}
	content, err := os.ReadFile(filepath.Join(f.root, "a.txt"))
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	want := world.DigestOf(content)
	if reads[0].Path != "a.txt" || reads[0].Digest != want {
		t.Fatalf("read record = %+v, want a.txt @ %s", reads[0], want)
	}
	if reads[0].Call != "call-read" {
		t.Fatalf("the read record did not get the call id: %+v", reads[0])
	}
}

func TestSendStopsAtMaxSteps(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
		ID: "call-again", Name: "read", Arguments: `{"path":"a.txt"}`,
	}}})
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("keep reading", 2))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if reply.Stopped != "max_steps" {
		t.Fatalf("stopped = %q, want max_steps", reply.Stopped)
	}
	if reply.Steps != 2 {
		t.Fatalf("steps = %d, want 2", reply.Steps)
	}

	session := f.files(t)
	toolEvents := 0
	for _, event := range session.Events {
		if event.Role == "tool" {
			toolEvents++
		}
	}
	if toolEvents != 2 {
		t.Fatalf("the session has %d tool events, want 2", toolEvents)
	}
}

func TestSendWithoutModelIs503(t *testing.T) {
	f := newFixture(t)

	response, raw := f.send(t, f.session.ID(), sendBody("go ahead", 0))
	if response.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status code %d, want 503: %s", response.StatusCode, raw)
	}
	message := string(raw)
	if !strings.Contains(message, "modelserver") || !strings.Contains(message, "-model") {
		t.Fatalf("the rejection does not tell operators how to configure it: %s", message)
	}
}

func TestSendRequiresAuth(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "nothing to do."})
	f := newFixtureWith(t, withModel(fake), nil)
	body := sendBody("go ahead", 0)
	path := "/v1/sessions/" + f.session.ID() + "/send"

	if response, _ := f.do(t, http.MethodPost, path, "", strings.NewReader(body)); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("without a token: status code %d, want 401", response.StatusCode)
	}
	if response, _ := f.do(t, http.MethodPost, path, "wrong", strings.NewReader(body)); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong token: status code %d, want 401", response.StatusCode)
	}
	if requests := fake.requests(); len(requests) != 0 {
		t.Fatalf("unauthorized requests hit the model %d times", len(requests))
	}
}

func TestSendMissingSessionIs404(t *testing.T) {
	fake := newFakeModel(t)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, "no-such-session", sendBody("go ahead", 0))
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("status code %d, want 404: %s", response.StatusCode, raw)
	}
}

func TestSendUsesConfiguredProviderAndModel(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "nothing to do."})
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("take a look", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	requests := fake.requests()
	if len(requests) != 1 {
		t.Fatalf("model was called %d times, want 1", len(requests))
	}
	if requests[0].Provider != "fake" || requests[0].Model != "fake-1" {
		t.Fatalf("defaults did not take effect: %+v", requests[0])
	}
	if requests[0].ID == "" {
		t.Fatal("the request did not carry an idempotency id")
	}
}

func TestSendOnlyFinalAssistantCarriesUsage(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{
			ToolCalls: []modelserver.ToolCall{{ID: "call-read", Name: "read", Arguments: `{"path":"a.txt"}`}},
			Usage:     modelserver.Usage{Input: 10, Output: 3, Reasoning: 2}, Ms: 100, TTFTMs: 20,
		},
		modelserver.ChatResponse{
			Text: "finished reading.", Usage: modelserver.Usage{Input: 20, Output: 7, Reasoning: 4},
			Ms: 200, TTFTMs: 30,
		},
	)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("read a.txt first", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("send status code %d: %s", response.StatusCode, raw)
	}
	events := f.files(t).Events
	final := store.Event{}
	assistants := 0
	for _, event := range events {
		if event.Type == "message" && event.Role == "assistant" {
			assistants++
			final = event
			if event.Output == 0 && (event.Input != 0 || event.CostUSD != 0 || event.Reasoning != 0) {
				t.Fatalf("an intermediate assistant event carried usage: %+v", event)
			}
		}
		if event.Type == "tool" && (event.Input != 0 || event.Output != 0 || event.CostUSD != 0 || event.Reasoning != 0) {
			t.Fatalf("a tool event carried usage: %+v", event)
		}
	}
	if assistants != 2 {
		t.Fatalf("assistant event count = %d", assistants)
	}
	if final.Input != 30 || final.Output != 10 || final.Reasoning != 6 {
		t.Fatalf("final assistant usage = %+v", final)
	}
	if final.Ms != 300 || final.TTFTMs != 50 {
		t.Fatalf("final assistant model timing = ms %d ttft %d, want 300/50", final.Ms, final.TTFTMs)
	}
}

func TestSendTPSUsesModelCallTime(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{
			ToolCalls: []modelserver.ToolCall{{ID: "call-read", Name: "read", Arguments: `{"path":"a.txt"}`}},
			Usage:     modelserver.Usage{Input: 10, Output: 10}, Ms: 100, TTFTMs: 20,
		},
		modelserver.ChatResponse{
			Text: "finished reading.", Usage: modelserver.Usage{Input: 20, Output: 20}, Ms: 200, TTFTMs: 30,
		},
	)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("read a.txt first", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("send status code %d: %s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if reply.TotalTps < 99.9 || reply.TotalTps > 100.1 || reply.Tps < 119.9 || reply.Tps > 120.1 {
		t.Fatalf("TPS = %v / %v, want 120 / 100", reply.Tps, reply.TotalTps)
	}
}
