package telemetry

import "testing"

func (__ractx *_ra78b20196Ctx) _ra78b20196Range16() {
	__ractx._ra78b20196RangeValue17()
	for _, __ractx.v5 = range __ractx.t7 {
		if _ra78b20196RunLoop(1, func() {
			__ractx._ra78b20196Loop18()
		}) {
			return
		}
	}
}
func (__ractx *_ra78b20196Ctx) execute() {
	__ractx._ra78b20196Step1()
	__ractx._ra78b20196If2()
	__ractx._ra78b20196Step6()
	__ractx._ra78b20196If7()
	__ractx._ra78b20196If11()
	__ractx._ra78b20196Step15()
	__ractx._ra78b20196Range16()
	{
		__ractx.t2 = __ractx.v4
		panic(_ra78b20196Return)
	}
}

var _ra78b20196Return = &struct{}{}

type _ra78b20196Loop struct {
	id        int
	breakLoop bool
}

func _ra78b20196RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra78b20196RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra78b20196Return {
		panic(value)
	}
}
func _ra78b20196RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra78b20196RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra78b20196RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra78b20196Loop)
	if !_ra78b20196LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra78b20196LoopMatches(signal _ra78b20196Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra78b20196All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra78b20196Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func findOTLPAttribute(t *testing.T, span otlpTestSpan, key string) otlpTestAttribute {
	t.Helper()
	for _, attr := range span.Attributes {
		if attr.Key == key {
			return attr
		}
	}
	t.Fatalf("span %q is missing attribute %q: %+v", span.Name, key, span.Attributes)
	return otlpTestAttribute{}
}
