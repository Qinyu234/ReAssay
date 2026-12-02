package fsops

import "sync"

// callKind labels one entry in the shared test ordering log.
type callKind string

const (
	callGateRead  callKind = "gate.read"
	callGateWrite callKind = "gate.write"
	callRootOpen  callKind = "root.open"
)

type call struct {
	kind callKind
	path string
}

// callLog is the shared, ordered event log used by test doubles and TestCallLog.
type callLog struct {
	mu      sync.Mutex
	entries []call
}

func (l *callLog) add(kind callKind, p string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, call{kind: kind, path: p})
}

func (l *callLog) snapshot() []call {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]call, len(l.entries))
	copy(out, l.entries)
	return out
}

func (l *callLog) reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = nil
}
