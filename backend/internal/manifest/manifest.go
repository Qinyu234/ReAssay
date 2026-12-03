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

const Source = "docs/engineering/api_contract.md"

const (
	PlaneHuman = "human"
	PlaneAgent = "agent"
)

const ParamPrincipalToken = "principal_token"

const (
	jsonSchemaObject  = "object"
	jsonSchemaString  = "string"
	jsonSchemaInteger = "integer"
	schemaUnresolved  = "x-unresolved"
	schemaDDLColumn   = "x-ddl-column"
)

var ErrContract = errors.New("api_contract.md is not machine-readable")

type Tool struct {
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	Section      string         `json:"x-section"`
	Plane        string         `json:"x-plane"`
	InputSchema  map[string]any `json:"inputSchema"`
	OutputSchema map[string]any `json:"outputSchema,omitempty"`
	Errors       []string       `json:"x-errors,omitempty"`
}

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

func Embedded() (Document, error) {
	once.Do(func() {
		embedErr = json.Unmarshal(golden, &embedded)
	})
	if embedErr != nil {
		return Document{}, fmt.Errorf("manifest: embedded golden is unparsable: %w", embedErr)
	}
	return embedded, nil
}

func Tools() []Tool {
	doc, err := Embedded()
	if err != nil {
		return nil
	}
	return doc.Tools
}

func Lookup(name string) (Tool, bool) {
	for _, t := range Tools() {
		if t.Name == name {
			return t, true
		}
	}
	return Tool{}, false
}

func Names() []string {
	tools := Tools()
	out := make([]string, 0, len(tools))
	for _, t := range tools {
		out = append(out, t.Name)
	}
	return out
}

func Golden() []byte {
	out := make([]byte, len(golden))
	copy(out, golden)
	return out
}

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

func SortedErrors(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}
