package modelserver_test

import "testing"

func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcCond34() bool {
	return len(__ractx.v5) == 0
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcStep36() {
	__ractx.v0.Fatal("no traces")
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcThen35() {
	__ractx._ra4dbc6bfcStep36()
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcIf33() {
	if __ractx._ra4dbc6bfcCond34() {
		__ractx._ra4dbc6bfcThen35()
	}
}
func (__ractx *_ra4dbc6bfcCtx) execute() {
	__ractx._ra4dbc6bfcStep1()
	__ractx._ra4dbc6bfcIf2()
	__ractx._ra4dbc6bfcStep6()
	__ractx._ra4dbc6bfcRange7()
	__ractx._ra4dbc6bfcIf33()
	{
		__ractx.t2 = __ractx.v5
		panic(_ra4dbc6bfcReturn)
	}
}

var _ra4dbc6bfcReturn = &struct{}{}

type _ra4dbc6bfcLoop struct {
	id        int
	breakLoop bool
}

func _ra4dbc6bfcRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4dbc6bfcRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4dbc6bfcReturn {
		panic(value)
	}
}
func _ra4dbc6bfcRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4dbc6bfcRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4dbc6bfcRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4dbc6bfcLoop)
	if !_ra4dbc6bfcLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4dbc6bfcLoopMatches(signal _ra4dbc6bfcLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4dbc6bfcAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4dbc6bfcAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestChatWritesTraceAndPropagates(t *testing.T) {
	__ractx := &_raafe7ace6Ctx{v0: t}
	defer func() {
		value := recover()
		_raafe7ace6RecoverReturn(value)
	}()
	defer func() {
		_raafe7ace6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
