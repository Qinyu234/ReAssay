package gateway

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

// decodeEnvelope decodes a response body into the wire Response shape, failing on
// anything that is not a JSON-RPC 2.0 envelope. It is the shared assertion helper
// for handlers that are driven directly (SSE errors, gate rejections).
func decodeEnvelope(t *testing.T, raw []byte) Response {
	t.Helper()
	var env Response
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("response is not JSON: %v (%s)", err, raw)
	}
	if env.JSONRPC != version2 {
		t.Fatalf(`jsonrpc = %q, want "2.0" (%s)`, env.JSONRPC, raw)
	}
	return env
}

// flushRecorder is an httptest recorder that is also an http.Flusher, which the SSE
// handler requires. Flushing a recorder is a no-op, so the frames accumulate in the
// body exactly as a client would receive them.
type flushRecorder struct {
	*httptest.ResponseRecorder
}

// Flush implements http.Flusher.
func (f flushRecorder) Flush() { f.ResponseRecorder.Flush() }
