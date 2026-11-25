package telemetry

import (
	"encoding/json"
	"testing"
)

func (__ractx *_ra48a0901fCtx) execute() {
	__ractx._ra48a0901fStep1()
	__ractx._ra48a0901fIf2()
	__ractx._ra48a0901fStep6()
	__ractx._ra48a0901fIf7()
	__ractx._ra48a0901fStep10()
	__ractx._ra48a0901fRange11()
	{
		__ractx.t2 = __ractx.v7
		panic(_ra48a0901fReturn)
	}
}

var _ra48a0901fReturn = &struct{}{}

type _ra48a0901fLoop struct {
	id        int
	breakLoop bool
}

func _ra48a0901fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra48a0901fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra48a0901fReturn {
		panic(value)
	}
}
func _ra48a0901fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra48a0901fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra48a0901fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra48a0901fLoop)
	if !_ra48a0901fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra48a0901fLoopMatches(signal _ra48a0901fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra48a0901fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra48a0901fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func decodeLine(t *testing.T, line []byte) map[string]any {
	t.Helper()
	var record map[string]any
	if err := json.Unmarshal(line, &record); err != nil {
		t.Fatalf("parse trace line %q: %v", string(line), err)
	}
	return record
}
func field(t *testing.T, record map[string]any, key string) any {
	t.Helper()
	value, ok := record[key]
	if !ok {
		t.Fatalf("missing field %s: %v", key, record)
	}
	return value
}
func stringField(t *testing.T, record map[string]any, key string) string {
	t.Helper()
	value, ok := field(t, record, key).(string)
	if !ok {
		t.Fatalf("field %s is not a string: %v", key, record[key])
	}
	return value
}
