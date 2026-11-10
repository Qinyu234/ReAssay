package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestScriptedAgentRunsRegisteredInstructions(t *testing.T) {
	server, _ := openTreeServer(t, map[string]string{"a.md": "hello\n"})
	grantManifest(t, server, "read@v1")
	grantManifest(t, server, "write@v1")

	report, status, err := server.runAgent(agentRequest{
		Planner:      "scripted",
		Instructions: []string{`read a.md`, `write b.md "from-agent\n"`},
		User:         "local",
	})
	if err != nil || status != http.StatusOK {
		t.Fatalf("scripted agent must run, status=%d err=%v report=%+v", status, err, report)
	}
	if !report.OK || len(report.Steps) != 2 {
		t.Fatalf("want 2 ok steps, got %+v", report)
	}
	if report.Steps[0].Effect != EffectOK || report.Steps[1].Effect != EffectOK {
		t.Fatalf("steps must be ok, got %+v", report.Steps)
	}
	body, ok, err := Job{World: server.Journal.Projected(), Store: server.Store}.Text("b.md")
	if err != nil || !ok || body != "from-agent\n" {
		t.Fatalf("agent write must land, ok=%v body=%q err=%v", ok, body, err)
	}
}

func TestAgentHTTPEndpoint(t *testing.T) {
	ts, server := testHTTPServer(t)
	grantManifest(t, server, "read@v1")

	payload, _ := json.Marshal(agentRequest{
		Planner:      "scripted",
		Instructions: []string{`read a.md`},
	})
	resp, err := http.Post(ts.URL+"/v1/agent/runs", "application/json", strings.NewReader(string(payload)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var report agentReport
	if err := json.NewDecoder(resp.Body).Decode(&report); err != nil {
		t.Fatal(err)
	}
	if !report.OK || len(report.Steps) != 1 {
		t.Fatalf("got %+v", report)
	}
}

func TestModelIsNetworkEvent(t *testing.T) {
	var sawAuth string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawAuth = r.Header.Get("Authorization")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"role": "assistant", "content": `["read a.md"]`}},
			},
		})
	}))
	t.Cleanup(upstream.Close)

	t.Setenv("REASSAY_MODEL_URL", upstream.URL)
	t.Setenv("REASSAY_MODEL_KEY", "secret-test")
	t.Setenv("REASSAY_MODEL_NAME", "test-model")

	server, _ := openTreeServer(t, map[string]string{"a.md": "x\n"})
	grantManifest(t, server, "model@v1")
	grantManifest(t, server, "read@v1")

	out := runText(t, server, `model "ping"`)
	if out.Effect != EffectOK {
		t.Fatalf("model network event must succeed, got %+v", out)
	}
	if !strings.Contains(string(out.Out), "network=model") || !strings.Contains(string(out.Out), "status=200") {
		t.Fatalf("out must name the network event, got %q", out.Out)
	}
	if sawAuth != "Bearer secret-test" {
		t.Fatalf("must forward bearer key, got %q", sawAuth)
	}

	report, status, err := server.runAgent(agentRequest{
		Planner: "model",
		Prompt:  "read the file",
		User:    "local",
	})
	if err != nil || status != http.StatusOK || !report.OK {
		t.Fatalf("model planner agent: status=%d err=%v report=%+v", status, err, report)
	}
	if len(report.Steps) != 1 || report.Steps[0].Instruction != `read a.md` {
		t.Fatalf("planned steps %+v", report.Steps)
	}
}

func TestModelRefusesWithoutURL(t *testing.T) {
	os.Unsetenv("REASSAY_MODEL_URL")
	server, _ := openTreeServer(t, map[string]string{"a.md": "x\n"})
	grantManifest(t, server, "model@v1")
	out := runText(t, server, `model "ping"`)
	if out.Effect == EffectOK {
		t.Fatalf("unset URL must refuse, got %+v", out)
	}
}
