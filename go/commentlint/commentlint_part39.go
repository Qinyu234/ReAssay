package commentlint

func (__ractx *_ra85159821Ctx) _ra85159821Cond13() bool {
	return __ractx.v0[__ractx.v5] == '"'
}
func (__ractx *_ra85159821Ctx) _ra85159821Then14() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v5+1, true
		panic(_ra85159821Return)
	}
}
func (__ractx *_ra85159821Ctx) _ra85159821If12() {
	if __ractx._ra85159821Cond13() {
		__ractx._ra85159821Then14()
	}
}
func (__ractx *_ra85159821Ctx) _ra85159821Step15() {
	__ractx.v5++
}
func (__ractx *_ra85159821Ctx) _ra85159821Then7() {
	__ractx._ra85159821If8()
	__ractx._ra85159821If12()
	__ractx._ra85159821Step15()
	panic(_ra85159821Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra85159821Ctx) _ra85159821If5() {
	if __ractx._ra85159821Cond6() {
		__ractx._ra85159821Then7()
	}
}
func (__ractx *_ra85159821Ctx) _ra85159821Cond17() bool {
	return __ractx.v0[__ractx.v5] == '\''
}
func (__ractx *_ra85159821Ctx) _ra85159821Cond20() bool {
	return __ractx.v5+1 < len(__ractx.v0) && __ractx.v0[__ractx.v5+1] == '\''
}
func (__ractx *_ra85159821Ctx) _ra85159821Step22() {
	__ractx.v5 += 2
}
func (__ractx *_ra85159821Ctx) _ra85159821Then21() {
	__ractx._ra85159821Step22()
	panic(_ra85159821Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra85159821Ctx) _ra85159821If19() {
	if __ractx._ra85159821Cond20() {
		__ractx._ra85159821Then21()
	}
}
func (__ractx *_ra85159821Ctx) _ra85159821Then18() {
	__ractx._ra85159821If19()
	{
		__ractx.t3, __ractx.t4 = __ractx.v5+1, true
		panic(_ra85159821Return)
	}
}
func (__ractx *_ra85159821Ctx) _ra85159821If16() {
	if __ractx._ra85159821Cond17() {
		__ractx._ra85159821Then18()
	}
}
func (__ractx *_ra85159821Ctx) _ra85159821Step23() {
	__ractx.v5++
}
func (__ractx *_ra85159821Ctx) _ra85159821Loop4() {
	__ractx._ra85159821If5()
	__ractx._ra85159821If16()
	__ractx._ra85159821Step23()
}
func (__ractx *_ra85159821Ctx) _ra85159821For2() {
	for __ractx._ra85159821Cond3() {
		if _ra85159821RunLoop(1, func() {
			__ractx._ra85159821Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra85159821Ctx) execute() {
	__ractx._ra85159821Step1()
	__ractx._ra85159821For2()
	{
		__ractx.t3, __ractx.t4 = len(__ractx.v0), false
		panic(_ra85159821Return)
	}
}

var _ra85159821Return = &struct{}{}

type _ra85159821Loop struct {
	id        int
	breakLoop bool
}
