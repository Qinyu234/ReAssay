// Package manifest owns the pinned RPC surface: the MCP `tools/list` manifest
// generated mechanically from docs/api_contract.md.
//
// Two artefacts live here:
//
//   - tools_golden.json — the generated manifest, checked in and embedded so the
//     daemon never reads docs/ at runtime.
//   - Generate — the pure function that turns contract bytes into that JSON,
//     used by tests to prove the golden file still matches the contract and to
//     prove the golden test has teeth (see mutate_test.go).
//
// Nothing here invents parameters: every tool's input schema is derived from the
// signature in the contract's TypeScript blocks, and any type name the contract
// never defines is emitted as an explicit x-unresolved marker rather than a
// guessed shape.
package manifest

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
)

// Source is the contract document this manifest is generated from.
const Source = "docs/api_contract.md"

// Plane names the credential plane a method belongs to. It is derived from the
// contract: a method whose signature carries ParamPrincipalToken is agent-plane
// (the token is passed through to the backend), everything else is human-plane
// (per-boot admin token, never leaves the process).
const (
	PlaneHuman = "human"
	PlaneAgent = "agent"
)

// ParamPrincipalToken is the agent-plane credential parameter name pinned by
// api_contract.md §1. It is the single source of truth for plane derivation here
// and for token extraction in internal/gateway.
const ParamPrincipalToken = "principal_token"

// JSON Schema keyword values, named so the lowering is grep-able.
const (
	jsonSchemaObject  = "object"
	jsonSchemaString  = "string"
	jsonSchemaInteger = "integer"
	schemaUnresolved  = "x-unresolved"
	schemaDDLColumn   = "x-ddl-column"
)

// ErrContract reports that the contract text could not be turned into a
// manifest. It is a build-time defect (the contract is checked in), never a
// runtime input error.
var ErrContract = errors.New("api_contract.md is not machine-readable")

// Tool is one MCP tools/list entry plus the ReAssay-specific annotations the
// gateway needs for routing. Field names follow the MCP wire shape for fields
// MCP defines; our additions are x-prefixed.
type Tool struct {
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	Section      string         `json:"x-section"`
	Plane        string         `json:"x-plane"`
	InputSchema  map[string]any `json:"inputSchema"`
	OutputSchema map[string]any `json:"outputSchema,omitempty"`
	Errors       []string       `json:"x-errors,omitempty"`
}

// Document is the whole generated artefact.
type Document struct {
	JSONRPC string `json:"jsonrpc"`
	Source  string `json:"x-source"`
	Tools   []Tool `json:"tools"`
}

//go:embed tools_golden.json
var golden []byte

var (
	once     sync.Once
	embedded Document
	embedErr error
)

// Embedded returns the embedded manifest. It is parsed once; the embedded bytes
// are the contract-verified golden file, so a parse failure is a build defect.
func Embedded() (Document, error) {
	once.Do(func() {
		embedErr = json.Unmarshal(golden, &embedded)
	})
	if embedErr != nil {
		return Document{}, fmt.Errorf("manifest: embedded golden is unparsable: %w", embedErr)
	}
	return embedded, nil
}

// Tools returns the embedded tool list in contract order.
func Tools() []Tool {
	doc, err := Embedded()
	if err != nil {
		return nil
	}
	return doc.Tools
}

// Lookup returns the tool with the given name.
func Lookup(name string) (Tool, bool) {
	for _, t := range Tools() {
		if t.Name == name {
			return t, true
		}
	}
	return Tool{}, false
}

// Names returns every method name in contract order.
func Names() []string {
	tools := Tools()
	out := make([]string, 0, len(tools))
	for _, t := range tools {
		out = append(out, t.Name)
	}
	return out
}

// Golden returns a copy of the embedded raw manifest bytes.
func Golden() []byte {
	out := make([]byte, len(golden))
	copy(out, golden)
	return out
}

// Canonical re-indents a manifest JSON document so comparisons are byte-stable.
func Canonical(raw []byte) ([]byte, error) {
	var doc Document
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("canonicalize manifest: %w", err)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, fmt.Errorf("canonicalize manifest: %w", err)
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// SortedErrors returns the error set in a stable order.
func SortedErrors(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}
