package configuration_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reassay/configuration"
	"testing"
)

func openStore(t *testing.T, path string) *configuration.Store {
	t.Helper()
	store, err := configuration.Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return store
}
func fullRevision() configuration.Revision {
	return configuration.Revision{Provider: "openai", Model: "gpt-x",
		Persona: "architect", Instructions: []string{"instruction_a",
			"instruction_b"}, Components: []configuration.Component{{Kind: "mcp",
			ID: "mcp_a", Version: "1.2.3"}, {Kind: "skill", ID: "skill_a",
			Version: "2"}, {Kind: "tool", ID: "tool_a", Version: "0.1"}},
		Budget: configuration.Budget{ContextTokens: 32000, MaxSteps: 8,
			Concurrency: 3}, Params: configuration.Params{Temperature: 0.7, MaxOutput: 2048, Thinking: "medium"}}
}
func TestOpenCreatePersistReload(t *testing.T) {
	__ractx := &_ra6c3ca0cdCtx{v0: t}
	defer func() {
		value := recover()
		_ra6c3ca0cdRecoverReturn(value)
	}()
	defer func() {
		_ra6c3ca0cdRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra6c3ca0cdCtx struct {
	v0  *testing.T
	v1  string
	v2  string
	v3  *configuration.Store
	v4  configuration.Configuration
	v5  configuration.Revision
	v6  error
	v7  configuration.Configuration
	v8  []configuration.Configuration
	v9  configuration.Configuration
	v10 configuration.Revision
	v11 configuration.Revision
	v12 os.FileInfo
	v13 fs.FileMode
	v14 os.FileInfo
	v15 error
	v16 fs.FileMode
	v17 []byte
	v18 struct {
		Configurations []map[string]json.RawMessage "json:\"configurations\""
	}
	v19    error
	v20    string
	v21    bool
	v22    map[string]json.RawMessage
	v23    error
	v24    []map[string]json.RawMessage
	v25    error
	v26    string
	v27    bool
	v28    error
	v29    *configuration.Store
	v30    configuration.Configuration
	v31    configuration.Revision
	defers []func()
	t33    []string
	t34    []string
}

func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep1() {
	__ractx.v1 = filepath.Join(__ractx.v0.TempDir(), "nested", "state")
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep2() {
	__ractx.v2 = filepath.Join(__ractx.v1, "configurations.json")
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep3() {
	__ractx.v3 = openStore(__ractx.v0, __ractx.v2)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep4() {
	__ractx.v4, __ractx.v5, __ractx.v6 = __ractx.v3.Create("Alpha", fullRevision())
}
