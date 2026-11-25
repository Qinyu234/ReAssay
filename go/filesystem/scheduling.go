package filesystem

import "reassay/bash"

func programWrites(atoms []bash.Atom) bool {
	for _, atom := range atoms {
		if atom.Write() {
			return true
		}
	}
	return false
}

func (m *Manager) submitWrite() uint64 {
	m.mu.Lock()
	ticket := m.next
	m.next++
	m.submitted++
	m.mu.Unlock()
	return ticket
}

func (m *Manager) waitWrite(ticket uint64) {
	m.mu.Lock()
	for m.serving != ticket {
		m.cond.Wait()
	}
	m.mu.Unlock()
}

func (m *Manager) finishWrite() {
	m.mu.Lock()
	m.serving++
	m.applied++
	m.cond.Broadcast()
	m.mu.Unlock()
}

func (m *Manager) barrier() {
	m.mu.Lock()
	want := m.submitted
	for m.applied < want {
		m.cond.Wait()
	}
	m.mu.Unlock()
}
