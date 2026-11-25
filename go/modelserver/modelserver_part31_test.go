package modelserver_test

import "encoding/json"

func (__ractx *_ra2920185fCtx) execute() {
	__ractx._ra2920185fStep1()
	__ractx._ra2920185fIf2()
	__ractx._ra2920185fStep7()
	__ractx._ra2920185fIf8()
	__ractx._ra2920185fStep12()
	__ractx._ra2920185fStep13()
	__ractx._ra2920185fIf14()
	{
		deferFn := __ractx.v8.Body.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra2920185fIf18()
	{
		__ractx.v9 = *new(struct {
			Requests *int              `json:"requests"`
			Recent   []json.RawMessage `json:"recent"`
		})
	}
	__ractx._ra2920185fIf22()
	__ractx._ra2920185fIf27()
	__ractx._ra2920185fIf31()
}

var _ra2920185fReturn = &struct{}{}

type _ra2920185fLoop struct {
	id        int
	breakLoop bool
}

func _ra2920185fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2920185fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2920185fReturn {
		panic(value)
	}
}
func _ra2920185fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2920185fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2920185fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2920185fLoop)
	if !_ra2920185fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2920185fLoopMatches(signal _ra2920185fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2920185fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2920185fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
