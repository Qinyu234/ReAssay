package main

import (
	"errors"
	"net/url"
	"strings"
	"testing"
)

// The delivery states are a fold, so these tests assert on the log rather than on
// any counter: queued, in flight and settled are three readings of the attempt
// chain, not three fields somebody has to keep in sync.

// inFlight plants the records a process leaves behind when it dies between the
// permit and the conclusion: the instruction arrived, an attempt opened, and
// nothing closed it.
func inFlight(t *testing.T, s *Server, callID, instruction string) {
	t.Helper()
	for _, record := range []any{
		CommandRecord{
			V: FormatVersion, Kind: KindCommand,
			CallID: callID, User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
			Instruction: instruction, At: 1000,
		},
		CallRecord{
			V: FormatVersion, Kind: KindCall,
			CallID: callID, Attempt: 1, User: "local",
			Capability: CapabilityWrite, Manifest: "write@v1",
			Effect: EffectPermit, GrantID: "g-write@v1", At: 1000,
		},
	} {
		if err := s.Journal.Append(record); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDeliveryStatesComeFromTheAttemptChain(t *testing.T) {
	server := newBareServer(t, t.TempDir())

	inFlight(t, server, "c-inflight", `write a.md "never concludes"`)
	if err := server.Journal.Append(CommandRecord{
		V: FormatVersion, Kind: KindCommand, CallID: "c-queued",
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
		Instruction: `write b.md "nobody took it"`, At: 1000,
	}); err != nil {
		t.Fatal(err)
	}
	settled, err := runAtom(t, server, "write@v1", []string{"s.md", "done\n"})
	if err != nil || !settled.Permitted() {
		t.Fatalf("the settled fixture must run: %+v %v", settled, err)
	}

	states := map[string]DeliveryState{}
	for _, entry := range server.Journal.Pool() {
		states[entry.CallID] = entry.State
	}
	if got := states["c-queued"]; got != DeliveryQueued {
		t.Fatalf("an instruction with no attempt is queued, got %q", got)
	}
	if got := states["c-inflight"]; got != DeliveryInflight {
		t.Fatalf("an open attempt is in flight, got %q", got)
	}
	if got := states[settled.CallID]; got != DeliverySettled {
		t.Fatalf("a concluded call is settled, got %q", got)
	}
}

func TestPendingIsTheUnsettledSet(t *testing.T) {
	server := newBareServer(t, t.TempDir())
	inFlight(t, server, "c-inflight", `write a.md "never concludes"`)
	if _, err := runAtom(t, server, "write@v1", []string{"s.md", "done\n"}); err != nil {
		t.Fatal(err)
	}

	pending := server.Journal.Pending()
	if len(pending) != 1 || pending[0].CallID != "c-inflight" {
		t.Fatalf("only the unsettled delivery is pending, got %+v", pending)
	}
	// A pending delivery has to be describable without guessing: the instruction,
	// who sent it, how many attempts it has had, and where it stopped.
	entry := pending[0]
	if entry.Command == nil || entry.Command.Instruction == "" || entry.Command.User == "" {
		t.Fatalf("a pending delivery must name its instruction and sender, got %+v", entry.Command)
	}
	if len(entry.Attempts) != 1 || entry.Effect != EffectPermit {
		t.Fatalf("a pending delivery must say where it stopped, got %+v", entry)
	}
}

func TestAbandonSettlesAnInflightDelivery(t *testing.T) {
	server := newBareServer(t, t.TempDir())
	inFlight(t, server, "c-crash", `write a.md "never"`)
	world := server.Journal.Projected()
	before := len(server.Journal.Calls())

	if err := server.Abandon("c-crash", "the process died mid-call"); err != nil {
		t.Fatalf("abandoning an in-flight delivery must succeed, got %v", err)
	}
	if pending := server.Journal.Pending(); len(pending) != 0 {
		t.Fatalf("abandoning must settle the delivery, still pending: %+v", pending)
	}

	calls := server.Journal.Calls()
	if len(calls) != before+1 {
		t.Fatalf("abandoning must append exactly one record, got %d new", len(calls)-before)
	}
	last := calls[len(calls)-1]
	if last.CallID != "c-crash" || last.Effect != EffectClosed || last.Code != CodeInterrupted {
		t.Fatalf("the dead letter must close the call as interrupted, got %+v", last)
	}
	if last.Attempt != 2 {
		t.Fatalf("the attempt count is the delivery count, want 2, got %d", last.Attempt)
	}
	if !strings.Contains(last.Detail, "process died") {
		t.Fatalf("the dead letter must keep the reason, got %q", last.Detail)
	}
	// The call keeps its identity: it is still the write that someone asked for.
	if last.Manifest != "write@v1" || last.User != "local" {
		t.Fatalf("abandoning must not rewrite who asked for what, got %+v", last)
	}
	if !sameFiles(server.Journal.Projected(), world) {
		t.Fatal("abandoning must not move the world")
	}
	if used := server.usedUses("g-write@v1"); used != 0 {
		t.Fatalf("an abandoned call must not spend the grant, used=%d", used)
	}
}

func TestAbandonIsIdempotentOnlyOnce(t *testing.T) {
	server := newBareServer(t, t.TempDir())
	inFlight(t, server, "c-crash", `write a.md "never"`)

	if err := server.Abandon("c-crash", ""); err != nil {
		t.Fatal(err)
	}
	if err := server.Abandon("c-crash", ""); !errors.Is(err, ErrNotPending) {
		t.Fatalf("a settled delivery must not be settled twice, got %v", err)
	}
	if err := server.Abandon("never-seen", ""); !errors.Is(err, ErrNotPending) {
		t.Fatalf("an unknown call is not pending, got %v", err)
	}
}

func TestPendingIsVisibleOverHTTP(t *testing.T) {
	ts, server := testHTTPServer(t)
	inFlight(t, server, "c-http", `write a.md "x"`)

	status, payload := getJSON(t, ts.URL+"/v1/pending")
	if status != 200 {
		t.Fatalf("GET /v1/pending must succeed, got %d", status)
	}
	rows, ok := payload["pending"].([]any)
	if !ok || len(rows) != 1 {
		t.Fatalf("the in-flight delivery must be listed, got %v", payload["pending"])
	}
	row, _ := rows[0].(map[string]any)
	if row["call_id"] != "c-http" || row["state"] != string(DeliveryInflight) {
		t.Fatalf("the row must say which delivery and where it stands, got %v", row)
	}
	if row["instruction"] != `write a.md "x"` {
		t.Fatalf("the row must carry the instruction, got %v", row["instruction"])
	}

	if code, _ := postFormNoRedirect(t, ts, "/v1/pending/abandon", url.Values{
		"call_id": {"c-http"}, "reason": {"operator says so"},
	}); code != 200 {
		t.Fatalf("abandoning over HTTP must succeed, got %d", code)
	}
	_, payload = getJSON(t, ts.URL+"/v1/pending")
	if rows, _ := payload["pending"].([]any); len(rows) != 0 {
		t.Fatalf("nothing must be pending after the dead letter, got %v", rows)
	}
	// Settling twice is a conflict, not a second conclusion.
	if code, _ := postFormNoRedirect(t, ts, "/v1/pending/abandon", url.Values{
		"call_id": {"c-http"},
	}); code != 409 {
		t.Fatalf("a second abandon must conflict, got %d", code)
	}
}

func TestHealthReportsThePendingCount(t *testing.T) {
	ts, server := testHTTPServer(t)
	inFlight(t, server, "c-health", `write a.md "x"`)

	status, payload := getJSON(t, ts.URL+"/v1/health")
	if status != 200 {
		t.Fatalf("health must succeed, got %d", status)
	}
	if got, ok := payload["pending"].(float64); !ok || got != 1 {
		t.Fatalf("health must report one pending delivery, got %v", payload["pending"])
	}
}
