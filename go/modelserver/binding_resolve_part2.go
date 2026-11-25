package modelserver

import "reassay/configuration"

func (__ractx *_ra7d01ecf5Ctx) _ra7d01ecf5Then7() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = configuration.Revision{}, nil, fail(errConflict, "configuration digest mismatch")
		panic(_ra7d01ecf5Return)
	}
}
func (__ractx *_ra7d01ecf5Ctx) _ra7d01ecf5If5() {
	if __ractx._ra7d01ecf5Cond6() {
		__ractx._ra7d01ecf5Then7()
	}
}
func (__ractx *_ra7d01ecf5Ctx) _ra7d01ecf5Step8() {
	__ractx.v7 = &ConfigurationBinding{ID: __ractx.v0.ID, Revision: __ractx.v1.Revision, Digest: __ractx.v5}
}
func (__ractx *_ra7d01ecf5Ctx) execute() {
	__ractx._ra7d01ecf5Step1()
	__ractx._ra7d01ecf5If2()
	__ractx._ra7d01ecf5If5()
	__ractx._ra7d01ecf5Step8()
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = __ractx.v1, __ractx.v7, nil
		panic(_ra7d01ecf5Return)
	}
}

var _ra7d01ecf5Return = &struct{}{}

type _ra7d01ecf5Loop struct {
	id        int
	breakLoop bool
}

func _ra7d01ecf5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7d01ecf5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7d01ecf5Return {
		panic(value)
	}
}
func _ra7d01ecf5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7d01ecf5RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7d01ecf5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7d01ecf5Loop)
	if !_ra7d01ecf5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7d01ecf5LoopMatches(signal _ra7d01ecf5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7d01ecf5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7d01ecf5Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
