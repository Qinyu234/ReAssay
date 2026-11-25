package auth

import "testing"

func (__ractx *_ra3beddf3bCtx) _ra3beddf3bRange10() {
	__ractx._ra3beddf3bRangeValue11()
	for __ractx.v4 = range __ractx.t7 {
		if _ra3beddf3bRunLoop(2, func() {
			__ractx._ra3beddf3bLoop12()
		}) {
			return
		}
	}
}
func (__ractx *_ra3beddf3bCtx) execute() {
	__ractx._ra3beddf3bStep1()
	__ractx._ra3beddf3bStep2()
	__ractx._ra3beddf3bRange3()
	__ractx._ra3beddf3bRange10()
}

var _ra3beddf3bReturn = &struct{}{}

type _ra3beddf3bLoop struct {
	id        int
	breakLoop bool
}

func _ra3beddf3bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3beddf3bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3beddf3bReturn {
		panic(value)
	}
}
func _ra3beddf3bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3beddf3bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3beddf3bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3beddf3bLoop)
	if !_ra3beddf3bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3beddf3bLoopMatches(signal _ra3beddf3bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3beddf3bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3beddf3bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func checkRightsFields(t *testing.T, fields map[string]bool) {
	t.Helper()
	want := map[string]bool{"read": true, "write": true, "exec": true, "net": true, "maxBytes": true, "maxAtoms": true}
	checkFieldSet(t, "Rights", fields, want)
}
func checkOptionsFields(t *testing.T, fields map[string]bool) {
	t.Helper()
	want := map[string]bool{"Read": true, "Write": true, "Exec": true, "Net": true, "MaxBytes": true, "MaxAtoms": true}
	checkFieldSet(t, "Options", fields, want)
}
