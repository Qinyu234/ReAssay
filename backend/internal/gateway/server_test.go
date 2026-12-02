package gateway

import (
	"errors"
	"testing"
)

// errBare is a non-contract error from a misbehaving backend, used to prove the
// transport maps it to ErrInternal without leaking its message.
var errBare = errors.New("pq: relation \"file_trees\" does not exist at /secret/path")

// newServerWith builds a Server over an arbitrary Backend for dispatch tests.
func newServerWith(t *testing.T, backend Backend) *Server {
	t.Helper()
	s, err := New(Options{
		Backend: backend,
		Admin:   MintForTest(testAdminByte),
		Port:    testPort,
		Logger:  discardLogger(),
		Now:     fixedClock(),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
}
