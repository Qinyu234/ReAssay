package manifest

import (
	"strings"
	"testing"
)

// This file is the meta-test the directive demands: proof that the golden test
// has TEETH. A golden test that passes for every input is worse than no test, so
// each case below mutates the contract text and asserts that generation either
// fails loudly or produces a manifest that the golden pin would reject.
//
// The property under test is: "if api_contract.md changes, the build breaks
// loudly, naming the drifted method." Not "generation succeeds".

// TestGoldenTestHasTeeth mutates the contract in the ways a real edit would and
// asserts each mutation is detected.
func TestGoldenTestHasTeeth(t *testing.T) {
	original := string(mustContract(t))
	baseline, err := Generate([]byte(original))
	if err != nil {
		t.Fatalf("baseline must generate: %v", err)
	}
	baseMethods := methodSet(baseline)
	if len(baseMethods) != 33 {
		t.Fatalf("baseline method count = %d, want 33", len(baseMethods))
	}

	cases := []struct {
		name    string
		mutate  func(string) string
		wantErr bool   // generation must fail
		gone    string // else: method that must disappear from the output
	}{
		{
			name: "method removed",
			mutate: func(s string) string {
				return strings.Replace(s, "workspace.list_roots", "workspace.list_roots_RENAMED", 1)
			},
			gone: "workspace.list_roots",
		},
		{
			name: "method renamed in place",
			mutate: func(s string) string {
				return strings.Replace(s, "eh.reconstruct", "eh.rebuild", 1)
			},
			gone: "eh.reconstruct",
		},
		{
			name: "parameter renamed (schema drift, same method set)",
			mutate: func(s string) string {
				return strings.Replace(s, "fs_cat({ path: string; base_snap_id: string })",
					"fs_cat({ file_path: string; base_snap_id: string })", 1)
			},
			gone: "", // same method set; the schema-level diff is what must trip
		},
		{
			name: "principal_token dropped (plane downgrade to human)",
			mutate: func(s string) string {
				return strings.Replace(s,
					`context.send({ context_id: string; idempotency_key: string; principal_token: string })`,
					`context.send({ context_id: string; idempotency_key: string })`, 1)
			},
			gone: "",
		},
		{
			name: "duplicate method declaration is a hard error",
			mutate: func(s string) string {
				return strings.Replace(s,
					"```ts\nfs_cat({ path: string; base_snap_id: string }) ->",
					"```ts\nfs_cat({ path: string; base_snap_id: string }) -> { content_base64: string; truncated: boolean }\nfs_cat({ path: string; base_snap_id: string }) ->", 1)
			},
			wantErr: true,
		},
		{
			name: "empty contract is a hard error",
			mutate: func(s string) string {
				return "# API Contract\n\nnothing here\n"
			},
			wantErr: true,
		},
		{
			name: "parameter without a type is a hard error",
			mutate: func(s string) string {
				return strings.Replace(s,
					"workspace.list_roots({ wp_id: string })",
					"workspace.list_roots({ wp_id })", 1)
			},
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mutated := tc.mutate(original)
			if mutated == original {
				t.Fatalf("mutation was a no-op; the test would prove nothing")
			}
			doc, err := Generate([]byte(mutated))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("mutation %q generated %d tools without error; the golden test would have no teeth",
						tc.name, len(doc.Tools))
				}
				return
			}
			if err != nil {
				// Failing generation is also a loud, acceptable outcome.
				return
			}

			// The mutation survived generation. That is only acceptable if the
			// golden comparison notices: either the method set changed, or the
			// marshalled bytes differ from the pinned golden.
			gotMethods := methodSet(doc)
			if tc.gone != "" {
				if gotMethods[tc.gone] {
					t.Fatalf("mutated contract still contains %q", tc.gone)
				}
			}
			if err := goldenWouldAccept(doc); err != nil {
				return // detected
			}
			t.Fatalf("mutation %q produced a manifest byte-identical to the golden file: the golden test cannot see it", tc.name)
		})
	}
}

// goldenWouldAccept mimics the assertion in TestGoldenMatchesContract: it returns
// an error when the candidate differs from the pinned golden.
func goldenWouldAccept(doc Document) error {
	want, err := Marshal(doc)
	if err != nil {
		return err
	}
	if string(want) == string(Golden()) {
		return nil
	}
	return errGoldenDrift
}

type goldenDrift struct{}

func (goldenDrift) Error() string { return "manifest differs from golden" }

var errGoldenDrift error = goldenDrift{}

func methodSet(doc Document) map[string]bool {
	out := make(map[string]bool, len(doc.Tools))
	for _, t := range doc.Tools {
		out[t.Name] = true
	}
	return out
}

// TestPlaneDerivationIsNotAccidental pins the security-relevant derivation in
// both directions: adding principal_token moves a method to the agent plane, and
// removing it moves it back. Without this, a generator bug could silently
// reclassify an agent method as human-plane (or vice versa) and the plain plane
// test would still pass because it reads the same table.
func TestPlaneDerivationIsNotAccidental(t *testing.T) {
	original := string(mustContract(t))

	withToken, err := Generate([]byte(strings.Replace(original,
		"fs_cat({ path: string; base_snap_id: string })",
		"fs_cat({ path: string; base_snap_id: string; principal_token: string })", 1)))
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if got := planeOf(withToken, "fs_cat"); got != PlaneAgent {
		t.Fatalf("fs_cat with principal_token: plane = %q, want %q", got, PlaneAgent)
	}

	withoutToken, err := Generate([]byte(strings.Replace(original,
		`context.send({ context_id: string; idempotency_key: string; principal_token: string })`,
		`context.send({ context_id: string; idempotency_key: string })`, 1)))
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if got := planeOf(withoutToken, "context.send"); got != PlaneHuman {
		t.Fatalf("context.send without principal_token: plane = %q, want %q", got, PlaneHuman)
	}
}

func planeOf(doc Document, name string) string {
	for _, tl := range doc.Tools {
		if tl.Name == name {
			return tl.Plane
		}
	}
	return ""
}

// FuzzGenerate asserts the generator is total over arbitrary contract text:
// never panics, and errors only through the typed contract error.
func FuzzGenerate(f *testing.F) {
	f.Add([]byte(mustContractReadForFuzz()))
	f.Add([]byte("# empty\n"))
	f.Add([]byte("### 1.1 X\n```ts\nm.a({ x: string }) -> { y: string }\n```\n"))
	f.Add([]byte("### 1.1 X\n```ts\nm.a({ x: }) ->\n```\n"))
	f.Add([]byte("### 1.1 X\n`a.b.c/d/e`\n"))
	f.Add([]byte("### 1.1 X\n```ts\nf({ a: Array<Array<{{{>> }) -> }\n```\n"))

	f.Fuzz(func(t *testing.T, doc []byte) {
		out, err := Generate(doc)
		if err != nil {
			return // total: an error is a legal outcome
		}
		if len(out.Tools) == 0 {
			t.Fatalf("successful generation with zero tools")
		}
		// Every emitted tool must be structurally usable: it has a name, a plane
		// from the closed set, and a closed object input schema. A schema that
		// lost this shape would let the gateway route on malformed data.
		for _, tool := range out.Tools {
			if tool.Name == "" {
				t.Fatalf("tool with empty name")
			}
			if tool.Plane != PlaneHuman && tool.Plane != PlaneAgent {
				t.Fatalf("%s: plane %q outside closed set", tool.Name, tool.Plane)
			}
			if tool.InputSchema["type"] != jsonSchemaObject {
				t.Fatalf("%s: inputSchema.type = %v", tool.Name, tool.InputSchema["type"])
			}
			// A prose-declared method (§1.6, no signature) must stay OPEN, because
			// its parameters are the DDL columns and a closed empty object would
			// reject every legitimate body. Everything with a signature must stay
			// closed (additionalProperties:false), which is the anti-invention rule.
			if _, prose := tool.InputSchema[schemaUnresolved]; prose {
				if tool.InputSchema["additionalProperties"] != true {
					t.Fatalf("%s: prose-declared schema must set additionalProperties=true", tool.Name)
				}
				continue
			}
			if tool.InputSchema["additionalProperties"] != false {
				t.Fatalf("%s: inputSchema must stay closed", tool.Name)
			}
		}
		// Marshal must also be total for anything Generate accepted.
		if _, err := Marshal(out); err != nil {
			t.Fatalf("Marshal of generated doc: %v", err)
		}
	})
}

func mustContractReadForFuzz() string {
	b, err := readContract()
	if err != nil {
		return ""
	}
	return string(b)
}
