package gateway

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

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

type flushRecorder struct {
	*httptest.ResponseRecorder
}

func (f flushRecorder) Flush() { f.ResponseRecorder.Flush() }
