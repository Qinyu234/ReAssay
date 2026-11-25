package configuration

import (
	"fmt"
	"sort"
)

func (s *Store) List() ([]Configuration, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Configuration, 0, len(s.configurations))
	for _, record := range s.configurations {
		out = append(out, record.Configuration)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt != out[j].CreatedAt {
			return out[i].CreatedAt < out[j].CreatedAt
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (s *Store) Get(id string) (Configuration, Revision, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	record, ok := s.configurations[id]
	if !ok {
		return Configuration{}, Revision{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	return record.Configuration, cloneRevision(record.Revisions[len(record.Revisions)-1]), nil
}

func (s *Store) Revisions(id string) ([]RevisionMeta, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	record, ok := s.configurations[id]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	out := make([]RevisionMeta, 0, len(record.Revisions))
	for i := len(record.Revisions) - 1; i >= 0; i-- {
		out = append(out, RevisionMeta{
			Revision: record.Revisions[i].Revision, CreatedAt: record.Revisions[i].CreatedAt,
		})
	}
	return out, nil
}

func (s *Store) Revision(id string, revision int64) (Revision, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	record, ok := s.configurations[id]
	if !ok {
		return Revision{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	for _, item := range record.Revisions {
		if item.Revision == revision {
			return cloneRevision(item), nil
		}
	}
	return Revision{}, fmt.Errorf("%w: revision %d for %s", ErrNotFound, revision, id)
}
