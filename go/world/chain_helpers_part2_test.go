package world

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func (__ractx *_rad61b432fCtx) execute() {
	__ractx._rad61b432fStep1()
	{
		__ractx.v3 = *new(strings.Builder)
	}
	__ractx._rad61b432fRange2()
	__ractx._rad61b432fIf11()
}

var _rad61b432fReturn = &struct{}{}

type _rad61b432fLoop struct {
	id        int
	breakLoop bool
}

func _rad61b432fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad61b432fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad61b432fReturn {
		panic(value)
	}
}
func _rad61b432fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad61b432fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad61b432fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad61b432fLoop)
	if !_rad61b432fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad61b432fLoopMatches(signal _rad61b432fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad61b432fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad61b432fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func chainRawLines(t *testing.T, chain *Chain) []string {
	t.Helper()
	raw, err := os.ReadFile(chain.Path())
	if err != nil {
		t.Fatalf("read chain: %v", err)
	}
	text := strings.TrimSuffix(string(raw), "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}
func writeChainRaw(t *testing.T, chain *Chain, lines []string) {
	t.Helper()
	content := ""
	if len(lines) > 0 {
		content = strings.Join(lines, "\n") + "\n"
	}
	if err := os.WriteFile(chain.Path(), []byte(content), 0o644); err != nil {
		t.Fatalf("write chain: %v", err)
	}
}
func jsonKeys(t *testing.T, raw []byte) map[string]bool {
	t.Helper()
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	out := make(map[string]bool, len(fields))
	for key := range fields {
		out[key] = true
	}
	return out
}
