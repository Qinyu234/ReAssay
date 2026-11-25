package modelserver_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reassay/modelserver"
	"reassay/telemetry"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

func _ra1032227dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1032227dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1032227dReturn {
		panic(value)
	}
}
func _ra1032227dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1032227dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1032227dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1032227dLoop)
	if !_ra1032227dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1032227dLoopMatches(signal _ra1032227dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1032227dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1032227dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestClientSendsSessionHeader(t *testing.T) {
	captured := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured <- r.Header.Get("X-ReAssay-Session")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(modelserver.ChatResponse{ID: "req", Model: "fake-1"})
	}))
	t.Cleanup(server.Close)
	recorder, err := telemetry.Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open telemetry: %v", err)
	}
	t.Cleanup(func() {
		_ = recorder.Close()
	})
	ctx, span := recorder.Start(context.Background(), "session.send",
		trace.SpanKindServer, attribute.String("session.id", "sess-client"))
	defer span.End()
	client := &modelserver.Client{BaseURL: server.URL, HTTP: server.Client()}
	if _, err := client.Chat(ctx, modelserver.ChatRequest{ID: modelserver.NewRequestID(),
		Provider: "x", Model: "y", Messages: []modelserver.Message{{Role: "user", Text: "hi"}}}); err != nil {
		t.Fatalf("call failed: %v", err)
	}
	select {
	case got := <-captured:
		if got != "sess-client" {
			t.Fatalf("X-ReAssay-Session = %q, want sess-client", got)
		}
	default:
		t.Fatal("the server did not receive X-ReAssay-Session")
	}
}
func TestClientRequiresID(t *testing.T) {
	client := &modelserver.Client{BaseURL: "http://127.0.0.1:1", HTTP: http.DefaultClient}
	if _, err := client.Chat(context.Background(), modelserver.ChatRequest{Provider: "x", Model: "y"}); err == nil {
		t.Fatal("missing id should report an error")
	} else if !strings.Contains(err.Error(), "id") {
		t.Fatalf("the error does not explain that id is missing: %v", err)
	}
}
