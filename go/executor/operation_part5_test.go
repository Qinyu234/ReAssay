package executor

func (__ractx *_ra89898d91Ctx) _ra89898d91Step5() {
	__ractx.v0.Fatalf("create default capability: %v", __ractx.v2)
}
func (__ractx *_ra89898d91Ctx) _ra89898d91Then4() {
	__ractx._ra89898d91Step5()
}
func (__ractx *_ra89898d91Ctx) _ra89898d91If2() {
	if __ractx._ra89898d91Cond3() {
		__ractx._ra89898d91Then4()
	}
}
func (__ractx *_ra89898d91Ctx) _ra89898d91Step6() {
	__ractx.v3, __ractx.v2 = (&Executor{}).plan(__ractx.v1, "s1",
		Call{ID: "call-edit", Name: "edit", Arguments: `{"path":"a.txt","old":"one","new":"two"}`})
}
func (__ractx *_ra89898d91Ctx) _ra89898d91Cond8() bool {
	return __ractx.v2 != nil || __ractx.v3.Denied
}
func (__ractx *_ra89898d91Ctx) _ra89898d91Step10() {
	__ractx.v0.Fatalf("edit plan failed: op=%+v err=%v", __ractx.v3, __ractx.v2)
}
func (__ractx *_ra89898d91Ctx) _ra89898d91Then9() {
	__ractx._ra89898d91Step10()
}
func (__ractx *_ra89898d91Ctx) _ra89898d91If7() {
	if __ractx._ra89898d91Cond8() {
		__ractx._ra89898d91Then9()
	}
}
func (__ractx *_ra89898d91Ctx) _ra89898d91Cond12() bool {
	return _raAny(func() bool {
		return __ractx.v3.Kind != "write"
	}, func() bool {
		return __ractx.v3.Path != "a.txt"
	}, func() bool {
		return __ractx.v3.Reversibility != "reversible"
	})
}
func (__ractx *_ra89898d91Ctx) _ra89898d91Step14() {
	__ractx.v0.Fatalf("edit plan = %+v", __ractx.v3)
}
func (__ractx *_ra89898d91Ctx) _ra89898d91Then13() {
	__ractx._ra89898d91Step14()
}
func (__ractx *_ra89898d91Ctx) _ra89898d91If11() {
	if __ractx._ra89898d91Cond12() {
		__ractx._ra89898d91Then13()
	}
}
func (__ractx *_ra89898d91Ctx) _ra89898d91Cond16() bool {
	return __ractx.v3.NeedsCheckpoint
}
func (__ractx *_ra89898d91Ctx) _ra89898d91Step18() {
	__ractx.v0.Fatalf("a reversible edit must not need a checkpoint: %+v", __ractx.v3)
}
func (__ractx *_ra89898d91Ctx) _ra89898d91Then17() {
	__ractx._ra89898d91Step18()
}
func (__ractx *_ra89898d91Ctx) _ra89898d91If15() {
	if __ractx._ra89898d91Cond16() {
		__ractx._ra89898d91Then17()
	}
}
func (__ractx *_ra89898d91Ctx) execute() {
	__ractx._ra89898d91Step1()
	__ractx._ra89898d91If2()
	__ractx._ra89898d91Step6()
	__ractx._ra89898d91If7()
	__ractx._ra89898d91If11()
	__ractx._ra89898d91If15()
}

var _ra89898d91Return = &struct{}{}

type _ra89898d91Loop struct {
	id        int
	breakLoop bool
}

func _ra89898d91RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
