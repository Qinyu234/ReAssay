package telemetry

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

type _raafa9f227Loop struct {
	id        int
	breakLoop bool
}

func _raafa9f227RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raafa9f227RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raafa9f227Return {
		panic(value)
	}
}
func _raafa9f227RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raafa9f227RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raafa9f227RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raafa9f227Loop)
	if !_raafa9f227LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raafa9f227LoopMatches(signal _raafa9f227Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raafa9f227All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raafa9f227Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestGRPCDisablesRemoteButKeepsLocal(t *testing.T) {
	clearOTLPEnv(t)
	server, captured := newOTLPCapture(t, http.StatusOK)
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", server.URL)
	t.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", "grpc")
	recorder, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got := recorder.RemoteEndpoint(); got != "" {
		t.Fatalf("RemoteEndpoint under grpc = %q, want empty", got)
	}
	if got := recorder.RemoteDisabled(); !strings.Contains(got, "grpc") {
		t.Fatalf("RemoteDisabled = %q, want it to mention grpc", got)
	}
	_, span := recorder.Start(context.Background(), "session.send", trace.SpanKindServer)
	span.End()
	if err := recorder.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if local := recordsByName(t, recorder.Path()); len(local) != 1 {
		t.Fatalf("local JSONL line count = %d, want 1", len(local))
	}
	select {
	case request := <-captured:
		t.Fatalf("a grpc configuration should not send OTLP requests: %+v", request)
	default:
	}
}
func TestResolveOTLPConfig(t *testing.T) {
	__ractx := &_raa29253c4Ctx{v0: t}
	defer func() {
		value := recover()
		_raa29253c4RecoverReturn(value)
	}()
	defer func() {
		_raa29253c4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
