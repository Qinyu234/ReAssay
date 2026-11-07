package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The text door is the transport for the capabilities that already exist: the
// body names one of the registered tools, and the executor does the rest. The
// endpoint adds no capability of its own.

func postInstruction(t *testing.T, url, text string) (int, map[string]any) {
	t.Helper()
	body, err := json.Marshal(map[string]any{"instruction": text})
	if err != nil {
		t.Fatal(err)
	}
	return postJSON(t, url, string(body))
}

func postInstructions(t *testing.T, url string, texts ...string) (int, map[string]any) {
	t.Helper()
	body, err := json.Marshal(map[string]any{"instructions": texts})
	if err != nil {
		t.Fatal(err)
	}
	return postJSON(t, url, string(body))
}

func stepsOf(t *testing.T, payload map[string]any) []map[string]any {
	t.Helper()
	raw, ok := payload["steps"].([]any)
	if !ok {
		t.Fatalf("the answer must carry steps, got %v", payload)
	}
	out := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		step, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("each step must be an object, got %v", item)
		}
		out = append(out, step)
	}
	return out
}

func toolPrefixesOf(t *testing.T, payload map[string]any) []string {
	t.Helper()
	raw, ok := payload["tools"].([]any)
	if !ok {
		t.Fatalf("the doc must carry tools, got %v", payload)
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		tool, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("each tool must be an object, got %v", item)
		}
		name, _ := tool["prefix"].(string)
		out = append(out, name)
	}
	return out
}

// TestCommandEndpointRunsAnInstruction is the transport for the capabilities that
// already exist: the body names one of the registered tools, and the executor does
// the rest. The endpoint adds no capability of its own.
func TestCommandEndpointRunsAnInstruction(t *testing.T) {
	ts, server := testHTTPServer(t)

	status, payload := postInstruction(t, ts.URL+"/v1/commands", `write a.md "hello"`)
	if status != 200 {
		t.Fatalf("a valid instruction must be accepted, got %d: %v", status, payload)
	}
	steps := stepsOf(t, payload)
	if payload["ok"] != true || len(steps) != 1 {
		t.Fatalf("one instruction is one step, and it succeeded: %v", payload)
	}
	if steps[0]["effect"] != EffectOK || steps[0]["mutated"] != true {
		t.Fatalf("the write must be permitted and must have moved the world, got %v", steps[0])
	}
	if frame, _ := steps[0]["frame"].(string); frame == "" {
		t.Fatalf("a world change must name its frame, got %v", steps[0])
	}

	body, err := server.Store.Get(server.Journal.Projected()["a.md"])
	if err != nil || string(body) != "hello" {
		t.Fatalf("the world must hold what the instruction said, got %q / %v", body, err)
	}
	commands := server.Journal.Commands()
	last := commands[len(commands)-1]
	if last.Origin != "api" {
		t.Fatalf("the call must say where it came from, got %q", last.Origin)
	}
	if last.Instruction != `write a.md "hello"` {
		t.Fatalf("the caller's own words must be recorded verbatim, got %q", last.Instruction)
	}
}

// TestCommandEndpointIgnoresCallerSuppliedIdentity: the body may say who it is;
// that is a claim, not an identity. The grant lookup uses the server's user, so a
// caller cannot reach another user's grants by asking nicely.
func TestCommandEndpointIgnoresCallerSuppliedIdentity(t *testing.T) {
	ts, server := testHTTPServer(t)

	body, err := json.Marshal(map[string]any{
		"instruction": `write a.md "x"`,
		"user":        "root",
		"grant":       "*",
	})
	if err != nil {
		t.Fatal(err)
	}
	if status, payload := postJSON(t, ts.URL+"/v1/commands", string(body)); status != 200 {
		t.Fatalf("the instruction is valid, got %d: %v", status, payload)
	}
	commands := server.Journal.Commands()
	if user := commands[len(commands)-1].User; user != "local" {
		t.Fatalf("identity must not come from the body, the call is recorded as %q", user)
	}
}

// TestCommandEndpointRefusesTextThatIsNotAnInstruction: a 400 means nothing was
// accepted, so nothing was recorded. A denial is not a 400 — it happened and it is
// in the log, so the caller gets it back with its class.
func TestCommandEndpointRefusesTextThatIsNotAnInstruction(t *testing.T) {
	ts, server := testHTTPServer(t)
	before := len(server.Journal.Commands())

	for _, tc := range []struct{ name, body string }{
		{"empty object", `{}`},
		{"blank text", `{"instruction":"   "}`},
		{"unknown prefix", `{"instruction":"nonsense a.md"}`},
		{"not json", `not json`},
	} {
		status, _ := postJSON(t, ts.URL+"/v1/commands", tc.body)
		if status != 400 {
			t.Fatalf("%s must be refused as a bad instruction, got %d", tc.name, status)
		}
	}
	if got := len(server.Journal.Commands()); got != before {
		t.Fatalf("a refused instruction must not be recorded, went from %d to %d", before, got)
	}
}

// TestCommandDoorRefusesWhatTheExecutorMustNotSee is the "never trust the caller"
// half: shape, size, flags and paths are settled before any call is recorded.
func TestCommandDoorRefusesWhatTheExecutorMustNotSee(t *testing.T) {
	ts, server := testHTTPServer(t)
	before := len(server.Journal.Commands())
	worldBefore := len(server.Journal.Projected())

	for _, tc := range []struct{ name, text string }{
		{"walk up", `write ../x "y"`},
		{"walk up in the middle", `write a/../../x "y"`},
		{"absolute", `write /etc/passwd "y"`},
		{"backslash", `write "a\\b" "y"`},
		{"hidden", `write .hidden "y"`},
		{"drive letter", `write C:x "y"`},
		{"reserved character", `write a:b "y"`},
		{"empty segment", `write a//b "y"`},
		{"undeclared flag", `read a.md @depth=3`},
		{"misspelt flag", `write a.md "x" @over_tombstne=true`},
		{"repeated flag", `write a.md "x" @over_tombstone=true @over_tombstone=false`},
		{"bad flag value", `edit a.md "old" "new" @replace_all=maybe`},
		{"flag that cannot apply", `edit a.md 1 1 "x" @replace_all=true`},
		{"control character", "write a.md \"a\x01b\""},
		{"too long", `write a.md "` + strings.Repeat("x", maxInstructionBytes) + `"`},
		{"too many arguments", `write a.md ` + strings.Repeat(`"x" `, maxFields+1)},
	} {
		status, payload := postInstruction(t, ts.URL+"/v1/commands", tc.text)
		if status != 400 {
			t.Fatalf("%s: %q must be refused before it runs, got %d: %v", tc.name, tc.text, status, payload)
		}
		if payload["error"] != "bad_instruction" {
			t.Fatalf("%s: the refusal must be classified as a bad instruction, got %v", tc.name, payload)
		}
	}
	if got := len(server.Journal.Commands()); got != before {
		t.Fatalf("refused text must never be recorded, went from %d to %d", before, got)
	}
	if _, ok := server.Journal.Projected()["x"]; ok {
		t.Fatalf("nothing refused may reach the world")
	}
	if got := len(server.Journal.Projected()); got != worldBefore {
		t.Fatalf("the world must be untouched, went from %d to %d keys", worldBefore, got)
	}
}

func TestCommandEndpointReportsADenialAsAnOutcome(t *testing.T) {
	root := t.TempDir()
	world := filepath.Join(root, "world")
	if err := os.MkdirAll(world, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(world, "a.md"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Imported from a mount, so no grants are issued: every call is denied.
	server, err := OpenServer(filepath.Join(root, "state"), world, func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.Close)
	ts := httptest.NewServer(server.handler())
	t.Cleanup(ts.Close)

	status, payload := postInstruction(t, ts.URL+"/v1/commands", `write a.md "y"`)
	if status != 200 {
		t.Fatalf("a recorded denial is an outcome, not a transport error, got %d", status)
	}
	steps := stepsOf(t, payload)
	if steps[0]["effect"] != EffectDeny {
		t.Fatalf("an un-granted call must be denied, got %v", steps[0])
	}
	if steps[0]["call_id"] == "" || steps[0]["code"] == "" {
		t.Fatalf("the answer must name the recorded call and its class, got %v", steps[0])
	}
	if payload["ok"] != false || payload["stopped_at"] != float64(0) {
		t.Fatalf("a denial stops a batch, got %v", payload)
	}
}

// TestCommandEndpointRunsABatchInOrder: one message is often several steps. They
// run in the order they were sent, each one authorized and recorded on its own.
func TestCommandEndpointRunsABatchInOrder(t *testing.T) {
	ts, server := testHTTPServer(t)

	status, payload := postInstructions(t, ts.URL+"/v1/commands",
		`write a.md "1"`, `append a.md "2"`, `read a.md`)
	if status != 200 {
		t.Fatalf("a valid batch must be accepted, got %d: %v", status, payload)
	}
	steps := stepsOf(t, payload)
	if payload["ok"] != true || len(steps) != 3 || payload["total"] != float64(3) {
		t.Fatalf("all three steps must run and report success, got %v", payload)
	}
	if _, stopped := payload["stopped_at"]; stopped {
		t.Fatalf("a batch that ran to the end must not claim it stopped, got %v", payload)
	}
	body, err := server.Store.Get(server.Journal.Projected()["a.md"])
	if err != nil || string(body) != "12" {
		t.Fatalf("the steps must apply in order, got %q / %v", body, err)
	}
	if out, _ := steps[2]["out"].(string); !strings.Contains(out, "12") {
		t.Fatalf("the last step must see what the earlier ones did, got %v", steps[2])
	}
}

// TestCommandEndpointStopsAtTheFirstFailure is the deliberate semantics of a
// batch: it stops, it does not compensate. What ran is history; undoing it is a
// decision a person makes after reading the log, not something a failed batch does
// quietly.
func TestCommandEndpointStopsAtTheFirstFailure(t *testing.T) {
	ts, server := testHTTPServer(t)

	status, payload := postInstructions(t, ts.URL+"/v1/commands",
		`write a.md "one"`, `delete_path a.md`, `write a.md "two"`, `write zz-never.md "never"`)
	if status != 200 {
		t.Fatalf("a recorded refusal is an outcome, got %d: %v", status, payload)
	}
	if payload["ok"] != false || payload["stopped_at"] != float64(2) {
		t.Fatalf("the batch must stop at the tombstoned step, got %v", payload)
	}
	steps := stepsOf(t, payload)
	if len(steps) != 3 {
		t.Fatalf("no step after the stop may run, got %d steps: %v", len(steps), steps)
	}
	// A permanent refusal is concluded by the broker as closed: it is not going
	// to succeed on a retry, so nothing re-drives it.
	if steps[2]["effect"] != EffectClosed || steps[2]["code"] != CodeTombstoned {
		t.Fatalf("the third step must be closed as tombstoned, got %v", steps[2])
	}
	projected := server.Journal.Projected()
	if _, ok := projected["a.md"]; ok {
		t.Fatalf("the stop must leave the world where the last good step put it")
	}
	if _, ok := projected["zz-never.md"]; ok {
		t.Fatalf("a step after the stop must not run")
	}
	if len(server.Journal.Commands()) != 3 {
		t.Fatalf("exactly the steps that were attempted are recorded, got %d", len(server.Journal.Commands()))
	}
}

// TestCommandDoorAdmitsTheWholeBatchFirst: the fourth step being nonsense must be
// known before the first step writes anything, otherwise a typo halfway through a
// message leaves a half-applied world behind.
func TestCommandDoorAdmitsTheWholeBatchFirst(t *testing.T) {
	ts, server := testHTTPServer(t)

	status, payload := postInstructions(t, ts.URL+"/v1/commands",
		`write zz1.md "one"`, `write zz2.md "two"`, `write ../escape "three"`)
	if status != 400 {
		t.Fatalf("a batch with one bad step is a bad batch, got %d: %v", status, payload)
	}
	if payload["index"] != float64(2) {
		t.Fatalf("the refusal must point at the step that was wrong, got %v", payload)
	}
	if len(server.Journal.Commands()) != 0 {
		t.Fatalf("nothing ran, so nothing is recorded, got %d", len(server.Journal.Commands()))
	}
	for _, name := range []string{"zz1.md", "zz2.md"} {
		if _, ok := server.Journal.Projected()[name]; ok {
			t.Fatalf("a refused batch must not have written its first steps (%s)", name)
		}
	}
}

func TestCommandDoorRefusesAnOversizedBatch(t *testing.T) {
	ts, server := testHTTPServer(t)
	before := len(server.Journal.Commands())
	texts := make([]string, maxInstructions+1)
	for i := range texts {
		texts[i] = fmt.Sprintf(`write f%d.md "x"`, i)
	}
	status, payload := postInstructions(t, ts.URL+"/v1/commands", texts...)
	if status != 400 {
		t.Fatalf("a batch above the limit must be refused, got %d: %v", status, payload)
	}
	if got := len(server.Journal.Commands()); got != before {
		t.Fatalf("nothing ran, so nothing is recorded, went from %d to %d", before, got)
	}
}

// TestCommandHelpListsEveryRunnableTool: the doc is generated from the registry, so
// it cannot advertise a word that does not run, and cannot miss one that does.
func TestCommandHelpListsEveryRunnableTool(t *testing.T) {
	ts, server := testHTTPServer(t)
	before := len(server.Journal.Commands())

	status, payload := getJSON(t, ts.URL+"/v1/commands")
	if status != 200 {
		t.Fatalf("help must be readable, got %d: %v", status, payload)
	}
	prefixes := toolPrefixesOf(t, payload)
	want := server.commandPrefixes()
	if len(prefixes) != len(want) {
		t.Fatalf("the doc must list every prefix: got %v, want %v", prefixes, want)
	}
	known := map[string]bool{}
	for _, prefix := range prefixes {
		known[prefix] = true
	}
	for _, prefix := range want {
		if !known[prefix] {
			t.Fatalf("the doc is missing %q, it lists %v", prefix, prefixes)
		}
	}
	if grammar, _ := payload["grammar"].(string); !strings.Contains(grammar, "<prefix>") {
		t.Fatalf("the doc must state the grammar, got %v", payload["grammar"])
	}
	if got := len(server.Journal.Commands()); got != before {
		t.Fatalf("reading the doc is not a call and must not be recorded, got %d new", got-before)
	}
}

// TestCommandHelpNamesAWordAndItsFlags: the doc is the answer to "which flags does
// this take", so it has to carry the declarations the door enforces.
func TestCommandHelpNamesAWordAndItsFlags(t *testing.T) {
	ts, _ := testHTTPServer(t)

	status, payload := postInstruction(t, ts.URL+"/v1/commands", "help write")
	if status != 200 {
		t.Fatalf("help is not an instruction and must always be answered, got %d: %v", status, payload)
	}
	doc, ok := payload["help"].(map[string]any)
	if !ok {
		t.Fatalf("the answer must carry the doc, got %v", payload)
	}
	prefixes := toolPrefixesOf(t, doc)
	if len(prefixes) != 1 || prefixes[0] != "write" {
		t.Fatalf("help write must narrow the doc to one word, got %v", prefixes)
	}
	tools := doc["tools"].([]any)
	write := tools[0].(map[string]any)
	meta, _ := write["meta"].([]any)
	if len(meta) != 2 || meta[0] != CodeOverTombstoneArg || meta[1] != "from[0-9]*" {
		t.Fatalf("the doc must list the declared flags, got %v", write["meta"])
	}
	if write["permission"] != string(PermWrite) || write["mutates"] != true {
		t.Fatalf("the doc must say what the word does to the world, got %v", write)
	}
	if manifests, _ := write["manifests"].([]any); len(manifests) == 0 {
		t.Fatalf("the doc must name the manifests behind the word, got %v", write)
	}
}

// TestCommandHelpDescribesTheArmThatRuns: three manifests share the word `read`,
// and only one of them is what typing `read` resolves to. The doc must describe
// that one, or it teaches a summary nobody will experience.
func TestCommandHelpDescribesTheArmThatRuns(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, payload := postInstruction(t, ts.URL+"/v1/commands", "help read")
	if status != 200 {
		t.Fatalf("help must be answered, got %d: %v", status, payload)
	}
	doc, _ := payload["help"].(map[string]any)
	tools, _ := doc["tools"].([]any)
	if len(tools) != 1 {
		t.Fatalf("help read must narrow the doc to one word, got %v", doc["tools"])
	}
	read := tools[0].(map[string]any)
	baseline, err := CapabilityFor("read.echo")
	if err != nil {
		t.Fatal(err)
	}
	if read["summary"] != baseline.Summary {
		t.Fatalf("the doc must describe the arm that runs, got %q want %q", read["summary"], baseline.Summary)
	}
	manifests, _ := read["manifests"].([]any)
	if len(manifests) == 0 || manifests[0] != "read@v1" {
		t.Fatalf("the canonical manifest must come first, got %v", manifests)
	}
	for _, id := range manifests {
		if strings.HasPrefix(id.(string), "tool.") {
			t.Fatalf("an alias whose id starts elsewhere is not a word anyone can type: %v", id)
		}
	}
}

func TestCommandHelpRefusesAWordNobodySpeaks(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, payload := postInstruction(t, ts.URL+"/v1/commands", "help nonsense")
	if status != 400 {
		t.Fatalf("an unknown word must be refused, got %d: %v", status, payload)
	}
	if detail, _ := payload["detail"].(string); !strings.Contains(detail, "known prefixes") {
		t.Fatalf("the refusal must say what the known words are, got %v", payload)
	}
}

// TestContractIsOneValueEverywhere: the fingerprint describes the build, so every
// door that reports it reports the same value, and writing to the world does not
// change what the build can be asked to do.
func TestContractIsOneValueEverywhere(t *testing.T) {
	ts, _ := testHTTPServer(t)
	if len(Contract()) != 12 {
		t.Fatalf("the contract must be a short digest, got %q", Contract())
	}

	_, health := getJSON(t, ts.URL+"/v1/health")
	_, doc := getJSON(t, ts.URL+"/v1/commands")
	_, all := postInstruction(t, ts.URL+"/v1/commands", "help")
	_, one := postInstruction(t, ts.URL+"/v1/commands", "help write")

	reported := map[string]any{
		"health":     health["contract"],
		"get help":   doc["contract"],
		"post help":  all["help"].(map[string]any)["contract"],
		"help write": one["help"].(map[string]any)["contract"],
	}
	for door, got := range reported {
		if got != Contract() {
			t.Fatalf("%s reports contract %v, the build speaks %q", door, got, Contract())
		}
	}

	if status, payload := postInstruction(t, ts.URL+"/v1/commands", `write a.md "x"`); status != 200 {
		t.Fatalf("the setup write must succeed, got %d: %v", status, payload)
	}
	_, after := getJSON(t, ts.URL+"/v1/health")
	if after["contract"] != Contract() {
		t.Fatalf("a world change must not move the contract, got %v", after["contract"])
	}
}

// TestContractMovesWithTheVocabularyNotWithProse is the definition written as a
// test: a flag, a manifest, a word or the grammar is contract; a summary or a
// display name is prose, and a contract that moved on prose would teach callers to
// ignore it.
func TestContractMovesWithTheVocabularyNotWithProse(t *testing.T) {
	server := &Server{Registry: seedPreRegistry()}
	base, err := server.commandDoc("")
	if err != nil {
		t.Fatal(err)
	}
	digest := contractDigest(base)
	if digest != Contract() {
		t.Fatalf("the contract must be the digest of this build's doc: %q vs %q", digest, Contract())
	}
	if len(base.Tools) == 0 {
		t.Fatal("the pre-registry must document at least one word")
	}

	prose := base
	prose.Tools = append([]ToolDoc{}, base.Tools...)
	prose.Tools[0].Summary = "words that changed"
	prose.Tools[0].Tool = "Renamed"
	if got := contractDigest(prose); got != digest {
		t.Fatalf("summaries and display names are not contract, got %q vs %q", got, digest)
	}

	for name, change := range map[string]func(*CommandDoc){
		"a declared flag": func(d *CommandDoc) { d.Tools[0].Meta = []string{"extra"} },
		"a manifest":      func(d *CommandDoc) { d.Tools[0].Manifests = []string{"x@v9"} },
		"a word":          func(d *CommandDoc) { d.Tools = d.Tools[1:] },
		"a permission":    func(d *CommandDoc) { d.Tools[0].Permission = "execute" },
		"the grammar":     func(d *CommandDoc) { d.Grammar += " and a pipe" },
	} {
		moved := base
		moved.Tools = append([]ToolDoc{}, base.Tools...)
		moved.Tools[0].Meta = append([]string{}, base.Tools[0].Meta...)
		moved.Tools[0].Manifests = append([]string{}, base.Tools[0].Manifests...)
		change(&moved)
		if got := contractDigest(moved); got == digest {
			t.Fatalf("%s must move the contract", name)
		}
	}

	// The response envelope is contract too: a renamed field breaks a peer as
	// surely as a renamed word.
	defer func(n int) { wireFields = wireFields[:n] }(len(wireFields))
	wireFields = append(wireFields, "extraField")
	if got := contractDigest(base); got == digest {
		t.Fatalf("the response envelope must move the contract")
	}
}

// TestContractMismatchIsNamed: a peer that says which vocabulary it wrote for is
// refused by name instead of being misunderstood.
func TestContractMismatchIsNamed(t *testing.T) {
	ts, server := testHTTPServer(t)
	before := len(server.Journal.Commands())

	body, err := json.Marshal(map[string]any{"instruction": `write a.md "x"`, "contract": "000000000000"})
	if err != nil {
		t.Fatal(err)
	}
	status, payload := postJSON(t, ts.URL+"/v1/commands", string(body))
	if status != 400 || payload["error"] != "contract_mismatch" {
		t.Fatalf("a different vocabulary must be refused by name, got %d: %v", status, payload)
	}
	if payload["want"] != Contract() || payload["got"] != "000000000000" {
		t.Fatalf("the refusal must name both vocabularies, got %v", payload)
	}
	if len(server.Journal.Commands()) != before {
		t.Fatalf("a refused contract must not be recorded")
	}

	body, err = json.Marshal(map[string]any{"instruction": `write a.md "x"`, "contract": Contract()})
	if err != nil {
		t.Fatal(err)
	}
	if status, payload := postJSON(t, ts.URL+"/v1/commands", string(body)); status != 200 {
		t.Fatalf("the same vocabulary must be accepted, got %d: %v", status, payload)
	}
}

// TestWireFieldsCoverEveryReply pins the declared envelope to the one actually
// produced: a field added to a response has to be declared, and declaring it moves
// the contract fingerprint.
func TestWireFieldsCoverEveryReply(t *testing.T) {
	ts, _ := testHTTPServer(t)
	declared := map[string]bool{}
	for _, field := range wireFields {
		declared[field] = true
	}
	seen := map[string]bool{}

	var collect func(any)
	collect = func(value any) {
		switch v := value.(type) {
		case map[string]any:
			for key, item := range v {
				seen[key] = true
				collect(item)
			}
		case []any:
			for _, item := range v {
				collect(item)
			}
		}
	}

	_, ok := postInstructions(t, ts.URL+"/v1/commands",
		`write w1.md "a"`, `append w1.md "b"`, `read w1.md`)
	collect(ok)
	// A refused step and the stop itself.
	_, stopped := postInstructions(t, ts.URL+"/v1/commands",
		`delete_path w1.md`, `write w1.md "c"`)
	collect(stopped)
	// The doc, in both its forms.
	_, doc := getJSON(t, ts.URL+"/v1/commands")
	collect(doc)
	_, help := postInstruction(t, ts.URL+"/v1/commands", "help write")
	collect(help)
	// A refused request.
	_, refused := postInstruction(t, ts.URL+"/v1/commands", "../etc/x")
	collect(refused)
	// A refused vocabulary: the only reply that carries want/got.
	body, err := json.Marshal(map[string]any{"instruction": `write w2.md "d"`, "contract": "nope"})
	if err != nil {
		t.Fatal(err)
	}
	_, mismatch := postJSON(t, ts.URL+"/v1/commands", string(body))
	collect(mismatch)

	for key := range seen {
		if !declared[key] {
			t.Fatalf("response field %q is not declared in wireFields — the contract cannot describe itself", key)
		}
	}
	for key := range declared {
		if !seen[key] {
			t.Fatalf("wireFields declares %q but no reply used it — the declaration has rotted", key)
		}
	}
}

func TestCommandEndpointRefusesAnyOtherMethod(t *testing.T) {
	ts, _ := testHTTPServer(t)
	resp, err := http.NewRequest("DELETE", ts.URL+"/v1/commands", nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{}
	got, err := client.Do(resp)
	if err != nil {
		t.Fatal(err)
	}
	defer got.Body.Close()
	if got.StatusCode != 405 {
		t.Fatalf("DELETE must be refused, got %d", got.StatusCode)
	}
}

// TestInstructionChoosesAVersion: `@manifest` is how a caller says which version
// of a word runs. The canonical arm stays the default, and the version that
// actually ran is what the record and the reply say.
func TestInstructionChoosesAVersion(t *testing.T) {
	ts, server := testHTTPServer(t)

	_, base := postInstruction(t, ts.URL+"/v1/commands", `read a.md`)
	plain := stepsOf(t, base)[0]
	if plain["manifest"] != "read@v1" {
		t.Fatalf("without @manifest the canonical arm runs, got %v", plain["manifest"])
	}
	original, _ := plain["out"].(string)

	_, upper := postInstruction(t, ts.URL+"/v1/commands", `read a.md @manifest=read@v2`)
	step := stepsOf(t, upper)[0]
	if step["effect"] != EffectOK {
		t.Fatalf("a granted version must run, got %v", step)
	}
	if step["manifest"] != "read@v2" {
		t.Fatalf("the reply must name the version that ran, got %v", step["manifest"])
	}
	got, _ := step["out"].(string)
	if want := "v2:" + strings.ToUpper(strings.TrimPrefix(original, "v1:")); got != want {
		t.Fatalf("read@v2 must be the upper arm: got %q, want %q", got, want)
	}

	commands := server.Journal.Commands()
	if len(commands) == 0 {
		t.Fatal("the chosen version must be recorded")
	}
	last := commands[len(commands)-1]
	if last.Manifest != "read@v2" {
		t.Fatalf("history must record the version that ran, got %q", last.Manifest)
	}
	if _, ok := last.Meta[MetaManifest]; ok {
		t.Fatal("@manifest is a resolution directive, not an argument to the tool")
	}
}

// TestVersionChoiceCannotInventAVersion keeps the door closed: a caller may pick
// among the versions a word already has, not name one into existence, not cross
// into another word, and not use the flag to smuggle an undeclared one.
func TestVersionChoiceCannotInventAVersion(t *testing.T) {
	ts, server := testHTTPServer(t)
	before := len(server.Journal.Commands())

	cases := []struct {
		name string
		text string
		want string
	}{
		{"no such version", `read a.md @manifest=read@v9`, "not a version"},
		{"empty value", `read a.md @manifest=`, "needs a manifest id"},
		{"another word's version", `write b.md "x" @manifest=read@v2`, "not a version of"},
		{"alias is not advertised", `read a.md @manifest=tool.fs_read@v1`, "not a version"},
		{"given twice", `read a.md @manifest=read@v2 @manifest=read@v3`, "given twice"},
		{"does not open other flags", `read a.md @manifest=read@v2 @replace_all=false`, "takes no @replace_all"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, payload := postInstruction(t, ts.URL+"/v1/commands", tc.text)
			if status != http.StatusBadRequest {
				t.Fatalf("%q must be refused at the door, got %d: %v", tc.text, status, payload)
			}
			if payload["error"] != "bad_instruction" {
				t.Fatalf("the refusal must name bad_instruction, got %v", payload["error"])
			}
			if detail, _ := payload["detail"].(string); !strings.Contains(detail, tc.want) {
				t.Fatalf("the refusal must say %q, got %q", tc.want, detail)
			}
		})
	}
	if after := len(server.Journal.Commands()); after != before {
		t.Fatalf("refused text must record nothing, %d -> %d", before, after)
	}
}

// TestVersionIsAuthorizedNotAssumed: choosing a version is not a way around the
// grant. A grant for read@v1 does not cover read@v2, and the denial is history.
func TestVersionIsAuthorizedNotAssumed(t *testing.T) {
	server := newGrantlessServer(t)
	if err := server.mutate(func() error {
		return server.Journal.Append(Grant{
			V: FormatVersion, Kind: KindGrant,
			GrantID:    "g-read-v1",
			User:       "local",
			Capability: CapabilityRead,
			Version:    "read@v1",
			Paths:      []string{"**"},
			IssuedBy:   "human:test",
			IssuedAt:   server.Now(),
		})
	}); err != nil {
		t.Fatal(err)
	}

	run := func(text string) Outcome {
		inst, err := server.Admit(text)
		if err != nil {
			t.Fatalf("%q must still be legal text: %v", text, err)
		}
		out, err := server.invoke(Invocation{
			User: "local", Capability: inst.Capability, Manifest: inst.Manifest, Origin: "test",
		}, text, inst.Args, inst.Meta)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}

	if out := run(`read a.md @manifest=read@v2`); out.Effect != EffectDeny || out.Code != string(DenialNoGrant) {
		t.Fatalf("a grant for read@v1 must not cover read@v2, got %+v", out)
	}
	if out := run(`read a.md @manifest=read@v1`); out.Effect != EffectOK {
		t.Fatalf("the granted version must run, got %+v", out)
	}

	denied := 0
	for _, call := range server.Journal.EffectiveCalls() {
		if call.Manifest == "read@v2" && call.Effect == EffectDeny {
			denied++
		}
	}
	if denied == 0 {
		t.Fatal("the denial must name the version it refused")
	}
}

// TestHelpAdvertisesTheVersionFlag: a caller cannot use what the doc never
// mentions, so the grammar and the reserved list both carry @manifest.
func TestHelpAdvertisesTheVersionFlag(t *testing.T) {
	ts, _ := testHTTPServer(t)
	_, doc := getJSON(t, ts.URL+"/v1/commands")
	grammar, _ := doc["grammar"].(string)
	if !strings.Contains(grammar, "@manifest=") {
		t.Fatalf("the grammar must spell the version flag, got %q", grammar)
	}
	raw, _ := doc["reserved"].([]any)
	found := false
	for _, item := range raw {
		if item == "@manifest" {
			found = true
		}
	}
	if !found {
		t.Fatalf("@manifest is reserved and must be listed, got %v", doc["reserved"])
	}
}

// TestNoCapabilityClaimsTheReservedFlag: the parser consumes @manifest before a
// capability runs, so a capability that declared it would be describing a flag
// it can never see.
func TestNoCapabilityClaimsTheReservedFlag(t *testing.T) {
	for impl, cap := range capabilityTable {
		for _, name := range cap.Meta {
			if name == MetaManifest {
				t.Fatalf("%s declares @manifest, which belongs to the call", impl)
			}
		}
	}
}
