package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// contractPath is the checked-in port this package is generated from. Tests run
// with the package directory as cwd.
const contractPath = "../../../docs/api_contract.md"

// mustContract reads the contract bytes.
func mustContract(t *testing.T) []byte {
	t.Helper()
	b, err := readContract()
	if err != nil {
		t.Fatalf("read contract %s: %v", contractPath, err)
	}
	return b
}

// readContract reads the contract bytes without a *testing.T, so the fuzz seed
// corpus can share the same path constant.
func readContract() ([]byte, error) {
	return os.ReadFile(filepath.Clean(contractPath))
}

// TestGoldenMatchesContract pins the method set and the generated schemas to the
// contract. Regenerate with: go test ./internal/manifest -run Golden -update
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

// diffNames reports the symmetric difference between the two documents' method
// sets; it is empty exactly when the sets agree.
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

// TestMethodSetIsTheContract is the human-readable pin: an explicit list that a
// reviewer can diff against §1 of api_contract.md. It is intentionally
// redundant with the golden file — when the contract changes, this list and the
// golden file must both be updated, which makes the change impossible to miss.
func TestMethodSetIsTheContract(t *testing.T) {
	want := []string{
		"workspace.list_roots",

		"eh.query", "eh.diff", "eh.reconstruct", "eh.fork", "eh.rollback_to", "branch.list",

		"session.list", "session.get",
		"context.read", "context.grep", "context.append", "context.send",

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

// TestPlanes pins the routing table: the security-relevant split between the
// per-boot admin token and the agent's principal_token. Every entry is asserted
// in both directions by the gateway's tests; this test pins the table itself.
func TestPlanes(t *testing.T) {
	agent := map[string]bool{
		"eh.fork":              true,
		"eh.rollback_to":       true,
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

// TestSchemasAreClosedObjects asserts the anti-invention rule from backend.md
// §0: no method may accept parameters the contract does not name. The eight §1.6
// meta CRUD methods are the single documented exception — the contract declares
// them in prose over "the DDL columns of the same names", so their schema is open
// and carries an x-unresolved marker saying why.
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
	// Exactly the ten §1.6 methods are prose-declared; a new one appearing means
	// the contract grew a method whose parameters nobody can validate.
	if proseDeclared != 10 {
		t.Fatalf("prose-declared methods = %d, want 10 (§1.6)", proseDeclared)
	}
}

// TestPaginationParamsAreDerivable asserts the two universal keyset-pagination
// parameters survive generation wherever the contract declares them, and that
// no method smuggles in an offset (the contract forbids offset pagination).
func TestPaginationParamsAreDerivable(t *testing.T) {
	paginated := []string{
		"eh.query", "session.list", "context.read",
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

// TestErrorsAreCaptured asserts the per-method error sets are carried into the
// manifest, since clients branch on them (unknown err is fatal by contract).
func TestErrorsAreCaptured(t *testing.T) {
	want := map[string][]string{
		"workspace.list_roots": {"ErrUnknownWorkspace"},
		"eh.fork":              {"ErrMountPathCollision", "ErrUnknownSnapshot", "ErrAmbiguousHlc", "ErrStaleBranch", "ErrCrossesIrreversible"},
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
