package configuration

import "time"

func (s *Store) Create(name string, content Revision) (Configuration, Revision, error) {
	if err := validateName(name); err != nil {
		return Configuration{}, Revision{}, err
	}
	normalizeRevision(&content)
	if err := validateRevision(&content); err != nil {
		return Configuration{}, Revision{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id, err := s.newIDLocked()
	if err != nil {
		return Configuration{}, Revision{}, err
	}
	now := time.Now().UnixMilli()
	content.Revision = 1
	content.CreatedAt = now
	record := &configurationRecord{
		Configuration: Configuration{
			ID: id, Name: name, LatestRevision: 1, CreatedAt: now, UpdatedAt: now,
		},
		Revisions: []Revision{cloneRevision(content)},
	}
	s.configurations[id] = record
	if err := s.persistLocked(); err != nil {
		delete(s.configurations, id)
		return Configuration{}, Revision{}, err
	}
	return record.Configuration, cloneRevision(record.Revisions[0]), nil
}
