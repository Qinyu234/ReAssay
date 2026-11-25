package telemetry

import "fmt"

func (__ractx *_ra95afc8ecCtx) _ra95afc8ecThen17() {
	{
		__ractx.t1 = fmt.Errorf("telemetry: close trace file: %w", __ractx.v6)
		panic(_ra95afc8ecReturn)
	}
}
func (__ractx *_ra95afc8ecCtx) _ra95afc8ecIf15() {
	if __ractx._ra95afc8ecCond16() {
		__ractx._ra95afc8ecThen17()
	}
}
func (__ractx *_ra95afc8ecCtx) execute() {
	__ractx._ra95afc8ecIf1()
	__ractx._ra95afc8ecStep4()
	{
		deferFn := __ractx.v3
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra95afc8ecStep5()
	__ractx._ra95afc8ecStep6()
	{
		__ractx.v6 = *new(error)
	}
	__ractx._ra95afc8ecIf7()
	__ractx._ra95afc8ecIf11()
	__ractx._ra95afc8ecIf15()
	{
		__ractx.t1 = nil
		panic(_ra95afc8ecReturn)
	}
}

var _ra95afc8ecReturn = &struct{}{}

type _ra95afc8ecLoop struct {
	id        int
	breakLoop bool
}

func _ra95afc8ecRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra95afc8ecRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra95afc8ecReturn {
		panic(value)
	}
}
func _ra95afc8ecRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra95afc8ecRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra95afc8ecRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra95afc8ecLoop)
	if !_ra95afc8ecLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra95afc8ecLoopMatches(signal _ra95afc8ecLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra95afc8ecAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra95afc8ecAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (r *Recorder) Path() string {
	if r == nil {
		return ""
	}
	return r.path
}
