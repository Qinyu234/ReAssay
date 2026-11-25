package world

import "sort"

func (__ractx *_ra34a3272eCtx) _ra34a3272eStep39() {
	__ractx.v10 = append(__ractx.v10, __ractx.v12)
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eLoop24() {
	__ractx._ra34a3272eIf25()
	__ractx._ra34a3272eIf28()
	__ractx._ra34a3272eStep31()
	__ractx._ra34a3272eIf32()
	__ractx._ra34a3272eIf36()
	__ractx._ra34a3272eStep39()
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eRange22() {
	__ractx._ra34a3272eRangeValue23()
	for _, __ractx.v11 = range __ractx.t14 {
		if _ra34a3272eRunLoop(1, func() {
			__ractx._ra34a3272eLoop24()
		}) {
			return
		}
	}
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eStep40() {
	sort.Strings(__ractx.v10)
}
func (__ractx *_ra34a3272eCtx) execute() {
	__ractx._ra34a3272eStep1()
	__ractx._ra34a3272eIf2()
	__ractx._ra34a3272eStep17()
	__ractx._ra34a3272eIf18()
	__ractx._ra34a3272eStep21()
	__ractx._ra34a3272eRange22()
	__ractx._ra34a3272eStep40()
	{
		__ractx.t2, __ractx.t3 = __ractx.v10, nil
		panic(_ra34a3272eReturn)
	}
}

var _ra34a3272eReturn = &struct{}{}

type _ra34a3272eLoop struct {
	id        int
	breakLoop bool
}

func _ra34a3272eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra34a3272eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra34a3272eReturn {
		panic(value)
	}
}
func _ra34a3272eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra34a3272eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra34a3272eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra34a3272eLoop)
	if !_ra34a3272eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra34a3272eLoopMatches(signal _ra34a3272eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra34a3272eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra34a3272eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
