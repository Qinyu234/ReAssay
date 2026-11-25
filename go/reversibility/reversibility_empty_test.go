package reversibility

import "testing"

func TestEmptyPlanIsReversible(t *testing.T) {
	__ractx := &_ra185d240cCtx{v0: t}
	defer func() {
		value := recover()
		_ra185d240cRecoverReturn(value)
	}()
	defer func() {
		_ra185d240cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra185d240cCtx struct {
	v0     *testing.T
	v1     Plan
	defers []func()
}

func (__ractx *_ra185d240cCtx) _ra185d240cStep1() {
	__ractx.v1 = Analyze(nil)
}
func (__ractx *_ra185d240cCtx) _ra185d240cCond3() bool {
	return __ractx.v1.Class != Reversible
}
func (__ractx *_ra185d240cCtx) _ra185d240cStep5() {
	__ractx.v0.Fatalf("empty plan class = %s, want reversible", __ractx.v1.Class)
}
func (__ractx *_ra185d240cCtx) _ra185d240cThen4() {
	__ractx._ra185d240cStep5()
}
func (__ractx *_ra185d240cCtx) _ra185d240cIf2() {
	if __ractx._ra185d240cCond3() {
		__ractx._ra185d240cThen4()
	}
}
func (__ractx *_ra185d240cCtx) _ra185d240cCond7() bool {
	return __ractx.v1.NeedsCheckpoint
}
func (__ractx *_ra185d240cCtx) _ra185d240cStep9() {
	__ractx.v0.Fatal("an empty plan should not require a checkpoint")
}
func (__ractx *_ra185d240cCtx) _ra185d240cThen8() {
	__ractx._ra185d240cStep9()
}
func (__ractx *_ra185d240cCtx) _ra185d240cIf6() {
	if __ractx._ra185d240cCond7() {
		__ractx._ra185d240cThen8()
	}
}
func (__ractx *_ra185d240cCtx) _ra185d240cCond11() bool {
	return len(__ractx.v1.Residuals) != 0
}
func (__ractx *_ra185d240cCtx) _ra185d240cStep13() {
	__ractx.v0.Fatalf("empty plan residual count = %d, want 0", len(__ractx.v1.Residuals))
}
func (__ractx *_ra185d240cCtx) _ra185d240cThen12() {
	__ractx._ra185d240cStep13()
}
func (__ractx *_ra185d240cCtx) _ra185d240cIf10() {
	if __ractx._ra185d240cCond11() {
		__ractx._ra185d240cThen12()
	}
}
func (__ractx *_ra185d240cCtx) execute() {
	__ractx._ra185d240cStep1()
	__ractx._ra185d240cIf2()
	__ractx._ra185d240cIf6()
	__ractx._ra185d240cIf10()
}

var _ra185d240cReturn = &struct{}{}

type _ra185d240cLoop struct {
	id        int
	breakLoop bool
}

func _ra185d240cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra185d240cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra185d240cReturn {
		panic(value)
	}
}
