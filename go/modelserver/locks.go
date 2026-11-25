package modelserver

import "sync"

type sessionLockEntry struct {
	mu   sync.Mutex
	refs int
}

type sessionLocks struct {
	mu      sync.Mutex
	entries map[string]*sessionLockEntry
}

func newSessionLocks() *sessionLocks {
	return &sessionLocks{entries: map[string]*sessionLockEntry{}}
}

func (s *sessionLocks) acquire(id string) func() {
	s.mu.Lock()
	entry, ok := s.entries[id]
	if !ok {
		entry = &sessionLockEntry{}
		s.entries[id] = entry
	}
	entry.refs++
	s.mu.Unlock()
	entry.mu.Lock()
	return func() { s.release(id, entry) }
}

func (s *sessionLocks) release(id string, entry *sessionLockEntry) {
	entry.mu.Unlock()
	s.mu.Lock()
	entry.refs--
	if entry.refs == 0 {
		delete(s.entries, id)
	}
	s.mu.Unlock()
}
