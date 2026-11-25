package scheduler

import "fmt"

func (__ractx *_ra10fcced5Ctx) _ra10fcced5Init2() {
	__ractx.v2 = 0
}
func (__ractx *_ra10fcced5Ctx) _ra10fcced5Cond3() bool {
	return __ractx.v2 < __ractx.v0.limit
}
func (__ractx *_ra10fcced5Ctx) _ra10fcced5Cond6() bool {
	return !__ractx.v0.outcomes[__ractx.v2].Started.IsZero() || __ractx.v0.outcomes[__ractx.v2].Err != nil
}
func (__ractx *_ra10fcced5Ctx) _ra10fcced5Then7() {
	panic(_ra10fcced5Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra10fcced5Ctx) _ra10fcced5If5() {
	if __ractx._ra10fcced5Cond6() {
		__ractx._ra10fcced5Then7()
	}
}
func (__ractx *_ra10fcced5Ctx) _ra10fcced5Cond9() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra10fcced5Ctx) _ra10fcced5IfInit10() {
	__ractx.v3 = __ractx.v1.Err()
}
func (__ractx *_ra10fcced5Ctx) _ra10fcced5Step12() {
	__ractx.v0.outcomes[__ractx.v2].Err = __ractx.v3
}
func (__ractx *_ra10fcced5Ctx) _ra10fcced5Then11() {
	__ractx._ra10fcced5Step12()
}
func (__ractx *_ra10fcced5Ctx) _ra10fcced5If8() {
	__ractx._ra10fcced5IfInit10()
	if __ractx._ra10fcced5Cond9() {
		__ractx._ra10fcced5Then11()
		return
	} else {
		__ractx._ra10fcced5Else13()
	}
}
func (__ractx *_ra10fcced5Ctx) _ra10fcced5Step14() {
	__ractx.v0.outcomes[__ractx.v2].Err = fmt.Errorf("scheduler: task %q was not scheduled",
		__ractx.v0.tasks[__ractx.v2].ID)
}
func (__ractx *_ra10fcced5Ctx) _ra10fcced5Else13() {
	__ractx._ra10fcced5Step14()
}
func (__ractx *_ra10fcced5Ctx) _ra10fcced5Loop4() {
	__ractx._ra10fcced5If5()
	__ractx._ra10fcced5If8()
}
func (__ractx *_ra10fcced5Ctx) _ra10fcced5Post15() {
	__ractx.v2++
}
func (__ractx *_ra10fcced5Ctx) _ra10fcced5For1() {
	__ractx._ra10fcced5Init2()
	for __ractx._ra10fcced5Cond3() {
		if _ra10fcced5RunLoop(1, func() {
			__ractx._ra10fcced5Loop4()
		}) {
			return
		}
		__ractx._ra10fcced5Post15()
	}
}
func (__ractx *_ra10fcced5Ctx) execute() {
	__ractx._ra10fcced5For1()
}

var _ra10fcced5Return = &struct{}{}

type _ra10fcced5Loop struct {
	id        int
	breakLoop bool
}

func _ra10fcced5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra10fcced5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra10fcced5Return {
		panic(value)
	}
}
