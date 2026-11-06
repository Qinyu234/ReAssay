package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

func seedPreRegistry() *Registry {
	r := NewRegistry()
	for _, m := range []Manifest{
		{ID: "tool.fetch@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "builtin:http", Determinism: "impure", SideEffects: []string{"network"}}},
		{ID: "tool.fs_read@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "builtin:fs", Determinism: "pure"}},
		{ID: "tool.fs_write@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "builtin:fs", Determinism: "impure", SideEffects: []string{"fs_write"}}},
		{ID: "ui.assay@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "ui", Determinism: "pure"}},
		{ID: "model.call@v1", Store: "pre", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Impl: "builtin:model", Determinism: "impure", SideEffects: []string{"model"}}},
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
