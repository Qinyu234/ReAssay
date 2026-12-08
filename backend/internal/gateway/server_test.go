package gateway

import (
	"errors"
	"testing"
)

var errBare = errors.New("pq: relation \"file_trees\" does not exist at /secret/path")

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
