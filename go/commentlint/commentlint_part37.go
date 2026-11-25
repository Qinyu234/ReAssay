package commentlint

func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step121() {
	__ractx.v6 = __ractx.v13 + 1
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step122() {
	__ractx.v7++
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Loop10() {
	__ractx._ra1ab69217Step11()
	__ractx._ra1ab69217For12()
	__ractx._ra1ab69217Step16()
	__ractx._ra1ab69217If17()
	__ractx._ra1ab69217Step21()
	__ractx._ra1ab69217Step22()
	__ractx._ra1ab69217Step23()
	__ractx._ra1ab69217If24()
	__ractx._ra1ab69217If34()
	__ractx._ra1ab69217If46()
	__ractx._ra1ab69217For57()
	__ractx._ra1ab69217Step121()
	__ractx._ra1ab69217Step122()
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217For8() {
	for __ractx._ra1ab69217Cond9() {
		if _ra1ab69217RunLoop(1, func() {
			__ractx._ra1ab69217Loop10()
		}) {
			return
		}
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond124() bool {
	return __ractx.v8
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step126() {
	__ractx.v5 = append(__ractx.v5, newFinding(__ractx.v0, __ractx.v1, __ractx.v9, len(__ractx.v1)))
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Then125() {
	__ractx._ra1ab69217Step126()
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217If123() {
	if __ractx._ra1ab69217Cond124() {
		__ractx._ra1ab69217Then125()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond128() bool {
	return __ractx.v11 != 0
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Then129() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v5, true
		panic(_ra1ab69217Return)
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217If127() {
	if __ractx._ra1ab69217Cond128() {
		__ractx._ra1ab69217Then129()
	}
}
func (__ractx *_ra1ab69217Ctx) execute() {
	__ractx._ra1ab69217Step1()
	__ractx._ra1ab69217Step2()
	__ractx._ra1ab69217Step3()
	__ractx._ra1ab69217Step4()
	__ractx._ra1ab69217Step5()
	__ractx._ra1ab69217Step6()
	{
		__ractx.v11 = *new(byte)
	}
	__ractx._ra1ab69217Step7()
	__ractx._ra1ab69217For8()
	__ractx._ra1ab69217If123()
	__ractx._ra1ab69217If127()
	{
		__ractx.t3, __ractx.t4 = __ractx.v5, false
		panic(_ra1ab69217Return)
	}
}

var _ra1ab69217Return = &struct{}{}

type _ra1ab69217Loop struct {
	id        int
	breakLoop bool
}

func _ra1ab69217RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
