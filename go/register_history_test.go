package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"path/filepath"
	"testing"
)

func TestUserRegisterEntersJournalAndSurvivesReopen(t *testing.T) {
	root := t.TempDir()
	server, err := OpenServer(root, "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	msg, ok, id := server.doRegister(formRequest(url.Values{
		"tier": {"T0"}, "id": {"read.user@v1"}, "version": {"1.0.0"},
		"impl": {"read.upper"}, "abstraction": {"user upper arm"},
	}), "")
	if !ok {
		t.Fatalf("register must succeed: %s", msg)
	}
	if id != "read.user@v1" {
		t.Fatalf("id=%q", id)
	}
	regs := server.Journal.Registers()
	if len(regs) != 1 || regs[0].Action != "register" || regs[0].Manifest.ID != id {
		t.Fatalf("journal must carry the register record, got %+v", regs)
	}
	if _, err := server.Registry.LookupVariant(id); err != nil {
		t.Fatalf("user arm must appear in AB table: %v", err)
	}
	server.Close()

	reopened, err := OpenServer(root, "", func() int64 { return 2000 })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(reopened.Close)
	if _, err := reopened.Registry.LookupVariant(id); err != nil {
		t.Fatalf("reopen from journal must restore user arm: %v", err)
	}
	if n := len(reopened.Journal.Registers()); n != 1 {
		t.Fatalf("register history length=%d", n)
	}
	_ = filepath.Join(root, "registry.json")
}

func TestMockEndpointReturnsPinsFromLastRun(t *testing.T) {
	ts, server := testHTTPServer(t)
	if _, err := server.runBacktest(backtestRequest{Variant: "read@v2", Mode: "replay"}); err != nil {
		t.Fatal(err)
	}
	status, body := getBody(t, ts, "/v1/mock")
	if status != http.StatusOK {
		t.Fatalf("mock must be 200, got %d / %s", status, body)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatal(err)
	}
	pins, _ := payload["pins"].([]any)
	if len(pins) == 0 {
		t.Fatalf("mock must return historical pins, got %s", body)
	}
	if note, _ := payload["note"].(string); note == "" {
		t.Fatal("mock must say it is not a selection verdict")
	}
}

func formRequest(v url.Values) *http.Request {
	r, _ := http.NewRequest(http.MethodPost, "/", nil)
	r.PostForm = v
	r.Form = v
	return r
}
