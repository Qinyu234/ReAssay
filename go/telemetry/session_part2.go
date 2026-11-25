package telemetry

import "go.opentelemetry.io/otel/codes"

func (__ractx *_ra29082be8Ctx) _ra29082be8Range8() {
	__ractx._ra29082be8RangeValue9()
	for _, __ractx.v4 = range __ractx.t7 {
		if _ra29082be8RunLoop(1, func() {
			__ractx._ra29082be8Loop10()
		}) {
			return
		}
	}
}
func (__ractx *_ra29082be8Ctx) execute() {
	__ractx._ra29082be8If1()
	__ractx._ra29082be8Step4()
	__ractx._ra29082be8If5()
	__ractx._ra29082be8Range8()
	{
		__ractx.t1 = ""
		panic(_ra29082be8Return)
	}
}

var _ra29082be8Return = &struct{}{}

type _ra29082be8Loop struct {
	id        int
	breakLoop bool
}

func _ra29082be8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra29082be8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra29082be8Return {
		panic(value)
	}
}
func _ra29082be8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra29082be8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra29082be8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra29082be8Loop)
	if !_ra29082be8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra29082be8LoopMatches(signal _ra29082be8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra29082be8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra29082be8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func StatusCode(code codes.Code) string {
	switch code {
	case codes.Ok:
		return "STATUS_CODE_OK"
	case codes.Error:
		return "STATUS_CODE_ERROR"
	default:
		return "STATUS_CODE_UNSET"
	}
}
