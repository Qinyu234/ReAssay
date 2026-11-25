package auth

import "testing"

func _ra43805573RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra43805573Loop)
	if !_ra43805573LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra43805573LoopMatches(signal _ra43805573Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra43805573All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra43805573Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestNegativeBudgetRejected(t *testing.T) {
	__ractx := &_ra4be262d0Ctx{v0: t}
	defer func() {
		value := recover()
		_ra4be262d0RecoverReturn(value)
	}()
	defer func() {
		_ra4be262d0RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra4be262d0Ctx struct {
	v0     *testing.T
	v1     []Options
	v2     Options
	v3     error
	v4     error
	defers []func()
	t6     []Options
}

func (__ractx *_ra4be262d0Ctx) _ra4be262d0Step1() {
	__ractx.v1 = []Options{{MaxBytes: -2}, {MaxAtoms: -2}, {MaxBytes: -100, MaxAtoms: -1}, {MaxBytes: -1, MaxAtoms: -100}}
}
func (__ractx *_ra4be262d0Ctx) _ra4be262d0RangeValue3() {
	__ractx.t6 = __ractx.v1
}
func (__ractx *_ra4be262d0Ctx) _ra4be262d0Cond6() bool {
	return __ractx.v3 == nil
}
func (__ractx *_ra4be262d0Ctx) _ra4be262d0IfInit7() {
	_, __ractx.v3 = Grant(__ractx.v2)
}
func (__ractx *_ra4be262d0Ctx) _ra4be262d0Step9() {
	__ractx.v0.Fatalf("Grant(%+v) should reject negatives other than -1", __ractx.v2)
}
func (__ractx *_ra4be262d0Ctx) _ra4be262d0Then8() {
	__ractx._ra4be262d0Step9()
}
func (__ractx *_ra4be262d0Ctx) _ra4be262d0If5() {
	__ractx._ra4be262d0IfInit7()
	if __ractx._ra4be262d0Cond6() {
		__ractx._ra4be262d0Then8()
	}
}
func (__ractx *_ra4be262d0Ctx) _ra4be262d0Loop4() {
	__ractx._ra4be262d0If5()
}
func (__ractx *_ra4be262d0Ctx) _ra4be262d0Range2() {
	__ractx._ra4be262d0RangeValue3()
	for _, __ractx.v2 = range __ractx.t6 {
		if _ra4be262d0RunLoop(1, func() {
			__ractx._ra4be262d0Loop4()
		}) {
			return
		}
	}
}
