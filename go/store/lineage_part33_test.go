package store

import "errors"

func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5If12() {
	__ractx._ra2b695dd5IfInit14()
	if __ractx._ra2b695dd5Cond13() {
		__ractx._ra2b695dd5Then15()
	}
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Step17() {
	__ractx.v6, __ractx.v3 = __ractx.v1.Children(__ractx.v2.ID())
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Cond19() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Step21() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Then20() {
	__ractx._ra2b695dd5Step21()
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5If18() {
	if __ractx._ra2b695dd5Cond19() {
		__ractx._ra2b695dd5Then20()
	}
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Cond23() bool {
	return len(__ractx.v6) != 1 || !__ractx.v6[0].Killed()
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Step25() {
	__ractx.v0.Fatalf("a killed child session should still appear in Children: %+v", __ractx.v6)
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Then24() {
	__ractx._ra2b695dd5Step25()
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5If22() {
	if __ractx._ra2b695dd5Cond23() {
		__ractx._ra2b695dd5Then24()
	}
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Cond27() bool {
	return !errors.Is(__ractx.v7, ErrKilled)
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5IfInit28() {
	_, __ractx.v7 = __ractx.v1.CreateChild(`/work/root`, "deepseek", "flash", __ractx.v4.ID(), 2)
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Step30() {
	__ractx.v0.Fatalf("a killed child session could still create a grandchild: %v", __ractx.v7)
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Then29() {
	__ractx._ra2b695dd5Step30()
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5If26() {
	__ractx._ra2b695dd5IfInit28()
	if __ractx._ra2b695dd5Cond27() {
		__ractx._ra2b695dd5Then29()
	}
}
func (__ractx *_ra2b695dd5Ctx) execute() {
	__ractx._ra2b695dd5Step1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra2b695dd5Step2()
	__ractx._ra2b695dd5If3()
	__ractx._ra2b695dd5Step7()
	__ractx._ra2b695dd5If8()
	__ractx._ra2b695dd5If12()
	__ractx._ra2b695dd5Step17()
	__ractx._ra2b695dd5If18()
	__ractx._ra2b695dd5If22()
	__ractx._ra2b695dd5If26()
}

var _ra2b695dd5Return = &struct{}{}

type _ra2b695dd5Loop struct {
	id        int
	breakLoop bool
}

func _ra2b695dd5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
