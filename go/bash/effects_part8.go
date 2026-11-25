package bash

import (
	"fmt"
	"reassay/world"
)

func _ra90f58311LoopMatches(signal _ra90f58311Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra90f58311All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra90f58311Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func gitEffect(shownCwd string, before, after resourceState) (result1 world.Effect) {
	__ractx := &_rab45e3b99Ctx{v0: shownCwd, v1: before, v2: after}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_rab45e3b99RecoverReturn(value)
	}()
	defer func() {
		_rab45e3b99RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab45e3b99Ctx struct {
	v0     string
	v1     resourceState
	v2     resourceState
	t3     world.Effect
	v4     string
	v5     string
	v6     string
	defers []func()
}

func (__ractx *_rab45e3b99Ctx) _rab45e3b99Step1() {
	__ractx.v4 = ""
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Case3() bool {
	return __ractx.v1.head != ""
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Step5() {
	__ractx.v4 = fmt.Sprintf("git -C %s reset --hard %s", __ractx.v0, __ractx.v1.head)
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99CaseBody4() {
	__ractx._rab45e3b99Step5()
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Case6() bool {
	return __ractx.v2.head != ""
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Step8() {
	__ractx.v4 = fmt.Sprintf("git -C %s update-ref -d HEAD", __ractx.v0)
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99CaseBody7() {
	__ractx._rab45e3b99Step8()
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Step10() {
	__ractx.v4 = fmt.Sprintf("git -C %s checkout -- . (discards worktree changes; confirm first)", __ractx.v0)
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99SwitchDefault9() {
	__ractx._rab45e3b99Step10()
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Case11() {
	if __ractx._rab45e3b99Case6() {
		__ractx._rab45e3b99CaseBody7()
		return
	} else {
		__ractx._rab45e3b99SwitchDefault9()
	}
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Case12() {
	if __ractx._rab45e3b99Case3() {
		__ractx._rab45e3b99CaseBody4()
		return
	} else {
		__ractx._rab45e3b99Case11()
	}
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Switch2() {
	__ractx._rab45e3b99Case12()
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Step13() {
	__ractx.v5 = ""
}
