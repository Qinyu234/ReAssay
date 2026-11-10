package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// seedPreRegistry is the closed pre-registry: manifests the host ships with.
// Each one names a builtin impl; a manifest whose impl is not in the table is
// declared-only and refuses to run (see builtins.go). The demo read variants
// live here too, so there is exactly one table of capabilities — the registry —
// rather than a parallel list beside it.
func seedPreRegistry() *Registry {
	r := NewRegistry()
	for _, m := range []Manifest{
		{ID: "read@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "read.echo", Determinism: "pure", Abstraction: "returns the observed bytes verbatim. The baseline."}},
		{ID: "read@v2", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "read.upper", Determinism: "pure", Abstraction: "upper-cases the observed bytes. One variable: case."}},
		{ID: "read@v3", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "read.trim", Determinism: "pure", Abstraction: "trims the observed bytes. One variable: whitespace."}},
		{ID: "write@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "write", Determinism: "impure", SideEffects: []string{"fs_write"}, Abstraction: "replaces a path's bytes. The commit produces the change, not the transform."}},

		// The rest of the ported capability set. Each is one impl, so a grant on
		// "<prefix>@v1" names exactly one behaviour.
		{ID: "edit@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "edit", Determinism: "pure", SideEffects: []string{"fs_write"}, Abstraction: "string replace or line span"}},
		{ID: "insert@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "insert", Determinism: "pure", SideEffects: []string{"fs_write"}, Abstraction: "insert one line at a 1-based position"}},
		{ID: "append@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "append", Determinism: "pure", SideEffects: []string{"fs_write"}, Abstraction: "append text to the end, adding no newline"}},
		{ID: "write_blob@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "write_blob", Determinism: "pure", SideEffects: []string{"fs_write"}, Abstraction: "put stored bytes at a path (content-address container)"}},
		{ID: "copy_path@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "copy_path", Determinism: "pure", SideEffects: []string{"fs_write"}, Abstraction: "copy a file; content is not stored twice"}},
		{ID: "move_path@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "move_path", Determinism: "pure", SideEffects: []string{"fs_write"}, Abstraction: "rename or move; no overwrite by default"}},
		{ID: "delete_path@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "delete_path", Determinism: "pure", SideEffects: []string{"fs_write"}, Abstraction: "remove a name; the bytes stay recoverable as a tombstone"}},
		{ID: "restore_path@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "restore_path", Determinism: "pure", SideEffects: []string{"fs_write"}, Abstraction: "lift a tombstone; content is exactly what it was"}},
		{ID: "list_dir@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "list_dir", Determinism: "pure", Abstraction: "direct children of a projected prefix"}},
		{ID: "stat_path@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "stat_path", Determinism: "pure", Abstraction: "file blob and size, or prefix children"}},
		{ID: "stat_blob@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "stat_blob", Determinism: "pure", Abstraction: "content address lookup in the object store"}},
		{ID: "grep@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "grep", Determinism: "pure", Abstraction: "line search over the committed world; output capped for an agent"}},
		{ID: "glob@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "glob", Determinism: "pure", Abstraction: "path match over the committed world; a glob, not a regex"}},
		{ID: "exec@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "exec", Determinism: "impure", SideEffects: []string{"process", "fs_write"}, Abstraction: "refused: free bash -c forbidden; path is FS-registered script → Compiler → Process"}},
		{ID: "compile@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "compile", Determinism: "pure", Abstraction: "FS-registered script → content-addressed Compiler artifact"}},
		{ID: "process@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "process", Determinism: "impure", SideEffects: []string{"process", "fs_write"}, Abstraction: "run a Compiler artifact in the world root; observe exit/output/changes"}},

		// The alias tier: names a client may speak before the host ships the real
		// thing. fetch/ui/model name an impl the table does not carry, so they
		// are registered, visible, and refuse to run (ErrNoImpl). fs_read and
		// fs_write alias read/write, so they already run.
		{ID: "tool.fetch@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "http", Determinism: "impure", SideEffects: []string{"network"}}},
		{ID: "tool.fs_read@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "read", Determinism: "pure"}},
		{ID: "tool.fs_write@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "write", Determinism: "impure", SideEffects: []string{"fs_write"}}},
		{ID: "ui.assay@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "ui", Determinism: "pure"}},
		{ID: "model@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "model", Determinism: "impure", SideEffects: []string{"network"}, Abstraction: "Network event: OpenAI-compatible chat via REASSAY_MODEL_URL"}},
		{ID: "model.call@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "model", Determinism: "impure", SideEffects: []string{"network"}, Abstraction: "alias id for emission targets; speak model@v1"}},
	} {
		r.RegisterPre(m)
	}
	return r
}

func (r *Registry) LoadUser(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(data) == 0 {
		return nil
	}
	var list []Manifest
	if err := json.Unmarshal(data, &list); err != nil {
		return fmt.Errorf("registry: bad user file: %w", err)
	}
	return r.update(func(s *registryState) error {
		for _, m := range list {
			if _, inPre := s.pre[m.ID]; inPre {
				continue
			}
			if _, exists := s.user[m.ID]; exists {
				continue
			}
			s.user[m.ID] = m
		}
		return nil
	})
}

func (r *Registry) SaveUser(path string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.state()
	list := make([]Manifest, 0, len(s.user))
	for id, m := range s.user {
		if _, clash := s.pre[id]; clash {
			return fmt.Errorf("registry: %q collision on persist", id)
		}
		list = append(list, m)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return writeJSONAtomic(path, list)
}
