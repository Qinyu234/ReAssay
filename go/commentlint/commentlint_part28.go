package commentlint

func skipQuoted(data []byte, start int, quote byte) (result1 int) {
	__ractx := &_ra44c48ee2Ctx{v0: data, v1: start, v2: quote}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra44c48ee2RecoverReturn(value)
	}()
	defer func() {
		_ra44c48ee2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra44c48ee2Ctx struct {
	v0     []byte
	v1     int
	v2     byte
	t3     int
	v4     int
	defers []func()
}

func (__ractx *_ra44c48ee2Ctx) _ra44c48ee2Step1() {
	__ractx.v4 = __ractx.v1 + 1
}
func (__ractx *_ra44c48ee2Ctx) _ra44c48ee2Cond3() bool {
	return __ractx.v4 < len(__ractx.v0)
}
func (__ractx *_ra44c48ee2Ctx) _ra44c48ee2Cond6() bool {
	return __ractx.v0[__ractx.v4] == '\\'
}
func (__ractx *_ra44c48ee2Ctx) _ra44c48ee2Step8() {
	__ractx.v4 += 2
}
func (__ractx *_ra44c48ee2Ctx) _ra44c48ee2Then7() {
	__ractx._ra44c48ee2Step8()
	panic(_ra44c48ee2Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra44c48ee2Ctx) _ra44c48ee2If5() {
	if __ractx._ra44c48ee2Cond6() {
		__ractx._ra44c48ee2Then7()
	}
}
func (__ractx *_ra44c48ee2Ctx) _ra44c48ee2Cond10() bool {
	return __ractx.v0[__ractx.v4] == __ractx.v2
}
func (__ractx *_ra44c48ee2Ctx) _ra44c48ee2Then11() {
	{
		__ractx.t3 = __ractx.v4 + 1
		panic(_ra44c48ee2Return)
	}
}
func (__ractx *_ra44c48ee2Ctx) _ra44c48ee2If9() {
	if __ractx._ra44c48ee2Cond10() {
		__ractx._ra44c48ee2Then11()
	}
}
func (__ractx *_ra44c48ee2Ctx) _ra44c48ee2Step12() {
	__ractx.v4++
}
func (__ractx *_ra44c48ee2Ctx) _ra44c48ee2Loop4() {
	__ractx._ra44c48ee2If5()
	__ractx._ra44c48ee2If9()
	__ractx._ra44c48ee2Step12()
}
func (__ractx *_ra44c48ee2Ctx) _ra44c48ee2For2() {
	for __ractx._ra44c48ee2Cond3() {
		if _ra44c48ee2RunLoop(1, func() {
			__ractx._ra44c48ee2Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra44c48ee2Ctx) execute() {
	__ractx._ra44c48ee2Step1()
	__ractx._ra44c48ee2For2()
	{
		__ractx.t3 = len(__ractx.v0)
		panic(_ra44c48ee2Return)
	}
}

var _ra44c48ee2Return = &struct{}{}

type _ra44c48ee2Loop struct {
	id        int
	breakLoop bool
}
