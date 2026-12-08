package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

const contractPath = "../../../docs/engineering/api_contract.md"

func mustContract(t *testing.T) []byte {
	t.Helper()
	b, err := readContract()
	if err != nil {
		t.Fatalf("read contract %s: %v", contractPath, err)
	}
	return b
}

func readContract() ([]byte, error) {
	return os.ReadFile(filepath.Clean(contractPath))
}

func TestGoldenMatchesContract(t *testing.T) {
	doc, err := Generate(mustContract(t))
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	want, err := Marshal(doc)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile("tools_golden.json", want, 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
		t.Logf("rewrote tools_golden.json (%d tools)", len(doc.Tools))
		return
	}

	got := Golden()
	if string(got) != string(want) {
		var gotDoc, wantDoc Document
		_ = json.Unmarshal(got, &gotDoc)
		_ = json.Unmarshal(want, &wantDoc)
		t.Fatalf("tools_golden.json is stale.\n  method set drift: %v\n  (regenerate with UPDATE_GOLDEN=1 go test ./internal/manifest -run Golden)",
			diffNames(gotDoc, wantDoc))
	}
}

func diffNames(a, b Document) []string {
	in := func(d Document) map[string]bool {
		m := map[string]bool{}
		for _, t := range d.Tools {
			m[t.Name] = true
		}
		return m
	}
	am, bm := in(a), in(b)
	var out []string
	for n := range am {
		if !bm[n] {
			out = append(out, "-"+n)
		}
	}
	for n := range bm {
		if !am[n] {
			out = append(out, "+"+n)
		}
	}
	sort.Strings(out)
	return out
}

func TestC1MethodsMatchContract(t *testing.T) {
	doc, err := Generate(mustContract(t))
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	generated := make(map[string]Tool, len(doc.Tools))
	for _, tool := range doc.Tools {
		generated[tool.Name] = tool
	}
	for _, name := range []string{
		"session.create", "session.append", "session.read", "session.grep", "session.glob", "session.archive",
		"context.create", "context.read", "context.grep", "context.archive",
	} {
		want, ok := generated[name]
		if !ok {
			t.Fatalf("contract did not generate %s", name)
		}
		got, ok := Lookup(name)
		if !ok {
			t.Fatalf("embedded golden missing %s", name)
		}
		wantRaw, err := Marshal(Document{Tools: []Tool{want}})
		if err != nil {
			t.Fatal(err)
		}
		gotRaw, err := Marshal(Document{Tools: []Tool{got}})
		if err != nil {
			t.Fatal(err)
		}
		if string(wantRaw) != string(gotRaw) {
			t.Fatalf("%s drift\nwant=%s\ngot=%s", name, wantRaw, gotRaw)
		}
	}
}

func TestMethodSetIsTheContract(t *testing.T) {
	want := []string{
		"workspace.list_roots",

		"history.query", "history.read_time", "history.diff", "history.reconstruct", "history.fork", "history.rollback_to", "history.record_irreversible",
		"branch.list",

		"session.create", "session.list", "session.get",
		"session.append", "session.read", "session.grep", "session.glob", "session.archive",
		"context.create", "context.read", "context.grep", "context.append", "context.send", "context.archive",

		"approval.list", "approval.decide", "session.grant.get",

		"fs_cat", "fs_sed_r",

		"meta.workspaces.list", "meta.workspaces.create",
		"meta.roots.add", "meta.roots.remove",
		"meta.presets.list", "meta.presets.upsert",
		"meta.endpoints.list", "meta.endpoints.upsert",
		"meta.app_connectors.list", "meta.app_connectors.upsert",

		"branch.head", "snapshot.get", "tree.list", "trace.query", "fs.grep",
	}
	got := Names()
	if len(got) != len(want) {
		t.Fatalf("manifest has %d tools, contract has %d:\n got: %v\nwant: %v", len(got), len(want), got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("tool order/name mismatch at %d: got %q want %q", i, got[i], want[i])
		}
	}
}

func TestPlanes(t *testing.T) {
	agent := map[string]bool{
		"history.fork":              true,
		"history.rollback_to":       true,
		"context.append":       true,
		"context.send":         true,
		"fs_cat":               false,
		"fs_sed_r":             false,
		"workspace.list_roots": false,
		"approval.decide":      false,
	}
	for _, tool := range Tools() {
		wantAgent, pinned := agent[tool.Name]
		if !pinned {
			if tool.Plane != PlaneHuman {
				t.Errorf("%s: plane = %q, want human (not pinned as agent)", tool.Name, tool.Plane)
			}
			continue
		}
		want := PlaneHuman
		if wantAgent {
			want = PlaneAgent
		}
		if tool.Plane != want {
			t.Errorf("%s: plane = %q, want %q", tool.Name, tool.Plane, want)
		}
	}
}

func TestSchemasAreClosedObjects(t *testing.T) {
	proseDeclared := 0
	for _, tool := range Tools() {
		if tool.InputSchema["type"] != "object" {
			t.Fatalf("%s: inputSchema.type = %v, want object", tool.Name, tool.InputSchema["type"])
		}
		if _, open := tool.InputSchema[schemaUnresolved]; open {
			proseDeclared++
			if tool.InputSchema["additionalProperties"] != true {
				t.Fatalf("%s: prose-declared schema must set additionalProperties=true", tool.Name)
			}
			continue
		}
		if v, ok := tool.InputSchema["additionalProperties"]; !ok || v != false {
			t.Fatalf("%s: inputSchema must set additionalProperties=false, got %v", tool.Name, v)
		}
		props, ok := tool.InputSchema["properties"].(map[string]any)
		if !ok {
			t.Fatalf("%s: inputSchema.properties is not an object", tool.Name)
		}
		for name, raw := range props {
			sch, ok := raw.(map[string]any)
			if !ok || len(sch) == 0 {
				t.Fatalf("%s.%s: empty schema (type could not be derived)", tool.Name, name)
			}
			if _, bad := sch[schemaUnresolved]; bad {
				t.Fatalf("%s.%s: unresolved type %v", tool.Name, name, sch[schemaUnresolved])
			}
		}
	}

	if proseDeclared != 10 {
		t.Fatalf("prose-declared methods = %d, want 10 (§1.5)", proseDeclared)
	}
}

func TestPaginationParamsAreDerivable(t *testing.T) {
	paginated := []string{
		"history.query", "session.list", "session.read", "session.grep", "session.glob", "context.read", "context.grep",
		"approval.list",
	}
	for _, name := range paginated {
		tool, ok := Lookup(name)
		if !ok {
			t.Fatalf("%s missing from manifest", name)
		}
		props := tool.InputSchema["properties"].(map[string]any)
		if _, ok := props["cursor"]; !ok {
			t.Errorf("%s: no cursor param", name)
		}
		if _, ok := props["limit"]; !ok {
			t.Errorf("%s: no limit param", name)
		}
		if _, bad := props["offset"]; bad {
			t.Errorf("%s: has an offset param; the contract forbids offset pagination", name)
		}
	}
}

func TestErrorsAreCaptured(t *testing.T) {
	want := map[string][]string{
		"workspace.list_roots": {"ErrUnknownWorkspace"},
		"history.fork":              {"ErrMountPathCollision", "ErrUnknownSnapshot", "ErrAmbiguousHlc", "ErrStaleBranch", "ErrCrossesIrreversible"},
		"context.send":         {"ErrArchivedContext", "ErrIdempotencyPayloadMismatch", "ErrSeqBlocked", "ErrTaintedEgress"},
		"approval.decide":      {"ErrTicketExpired", "ErrTicketConsumed", "ErrConfirmationMismatch"},
		"fs_cat":               {"ErrPathRejected", "ErrUnauthorizedScope", "ErrStaleBaseSnap"},
	}
	for name, errs := range want {
		tool, ok := Lookup(name)
		if !ok {
			t.Fatalf("%s missing", name)
		}
		for _, e := range errs {
			found := false
			for _, got := range tool.Errors {
				if got == e {
					found = true
				}
			}
			if !found {
				t.Errorf("%s: missing error %s (have %v)", name, e, tool.Errors)
			}
		}
	}
}
