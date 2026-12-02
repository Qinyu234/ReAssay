package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveSchemaDocFromRepoRoot(t *testing.T) {
	// ddl_test.go uses ../../../docs from internal/store — repo root is three levels up.
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	path, err := ResolveSchemaDoc(here)
	if err != nil {
		t.Fatalf("ResolveSchemaDoc: %v", err)
	}
	if filepath.Base(path) != SchemaDocName {
		t.Fatalf("got %q, want basename %q", path, SchemaDocName)
	}
	blocks, err := Script(path)
	if err != nil {
		t.Fatalf("Script: %v", err)
	}
	if len(blocks) != SchemaBlockCount {
		t.Fatalf("blocks = %d, want %d", len(blocks), SchemaBlockCount)
	}
}

func TestBootstrapAppliesAndVerifies(t *testing.T) {
	blocks, err := Script(schemaDocPath)
	if err != nil {
		t.Fatalf("Script: %v", err)
	}
	want, err := ParseCatalog(blocks)
	if err != nil {
		t.Fatalf("ParseCatalog: %v", err)
	}
	live := make([]MasterRow, 0, 64)
	for _, name := range want.Tables {
		live = append(live, MasterRow{Type: "table", Name: name})
	}
	for _, name := range want.Triggers {
		live = append(live, MasterRow{Type: "trigger", Name: name})
	}
	for _, name := range want.Indexes {
		live = append(live, MasterRow{Type: "index", Name: name})
	}
	eng := &fakeEngine{masterRows: live}
	if err := Bootstrap(context.Background(), eng, schemaDocPath); err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}
	if eng.beginCalls != 1 {
		t.Errorf("BeginTx during Bootstrap = %d, want 1", eng.beginCalls)
	}
	if eng.commits != 1 {
		t.Errorf("commits during Bootstrap = %d, want 1", eng.commits)
	}
}
