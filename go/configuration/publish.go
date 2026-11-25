package configuration

import (
	"fmt"
	"time"
)

func (s *Store) Publish(id string, expectedRevision int64, name string, content Revision) (Configuration, Revision, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.configurations[id]
	if !ok {
		return Configuration{}, Revision{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if current.LatestRevision != expectedRevision {
		return Configuration{}, Revision{}, fmt.Errorf(
			"%w: %s has revision %d, expected %d",
			ErrConflict, id, current.LatestRevision, expectedRevision,
		)
	}
	if err := validateName(name); err != nil {
		return Configuration{}, Revision{}, err
	}
	normalizeRevision(&content)
	if err := validateRevision(&content); err != nil {
		return Configuration{}, Revision{}, err
	}
	now := time.Now().UnixMilli()
	nextRevision := current.LatestRevision + 1
	content.Revision = nextRevision
	content.CreatedAt = now
	next := &configurationRecord{
		Configuration: Configuration{
			ID: current.ID, Name: name, LatestRevision: nextRevision,
			CreatedAt: current.CreatedAt, UpdatedAt: now,
		},
		Revisions: make([]Revision, 0, len(current.Revisions)+1),
	}
	for _, revision := range current.Revisions {
		next.Revisions = append(next.Revisions, cloneRevision(revision))
	}
	next.Revisions = append(next.Revisions, cloneRevision(content))
	s.configurations[id] = next
	if err := s.persistLocked(); err != nil {
		s.configurations[id] = current
		return Configuration{}, Revision{}, err
	}
	return next.Configuration, cloneRevision(next.Revisions[len(next.Revisions)-1]), nil
}
