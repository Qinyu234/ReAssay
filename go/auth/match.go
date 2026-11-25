package auth

func matchSegment(pattern, segment string) (result1 bool) {
	__ractx := &_ra385a340aCtx{v0: pattern, v1: segment}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra385a340aRecoverReturn(value)
	}()
	defer func() {
		_ra385a340aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra385a340aCtx struct {
	v0     string
	v1     string
	t2     bool
	v3     []rune
	v4     []rune
	v5     int
	v6     int
	v7     int
	v8     int
	defers []func()
}

func (__ractx *_ra385a340aCtx) _ra385a340aStep1() {
	__ractx.v3 = []rune(__ractx.v0)
	__ractx.v4 = []rune(__ractx.v1)
	__ractx.v5, __ractx.v6 = 0, 0
	__ractx.v7 = -1
	__ractx.v8 = 0
}
func (__ractx *_ra385a340aCtx) _ra385a340aCond3() bool {
	return __ractx.v6 < len(__ractx.v4)
}
func (__ractx *_ra385a340aCtx) _ra385a340aCond6() bool {
	return __ractx.v5 < len(__ractx.v3) && __ractx.v3[__ractx.v5] == '*'
}
func (__ractx *_ra385a340aCtx) _ra385a340aStep8() {
	__ractx.v7 = __ractx.v5
	__ractx.v8 = __ractx.v6
	__ractx.v5++
}
func (__ractx *_ra385a340aCtx) _ra385a340aThen7() {
	__ractx._ra385a340aStep8()
	panic(_ra385a340aLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra385a340aCtx) _ra385a340aIf5() {
	if __ractx._ra385a340aCond6() {
		__ractx._ra385a340aThen7()
	}
}
func (__ractx *_ra385a340aCtx) _ra385a340aCond10() bool {
	return __ractx.v5 < len(__ractx.v3) && __ractx.v3[__ractx.v5] == __ractx.v4[__ractx.v6]
}
func (__ractx *_ra385a340aCtx) _ra385a340aStep12() {
	__ractx.v5++
	__ractx.v6++
}
func (__ractx *_ra385a340aCtx) _ra385a340aThen11() {
	__ractx._ra385a340aStep12()
	panic(_ra385a340aLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra385a340aCtx) _ra385a340aIf9() {
	if __ractx._ra385a340aCond10() {
		__ractx._ra385a340aThen11()
	}
}
func (__ractx *_ra385a340aCtx) _ra385a340aCond14() bool {
	return __ractx.v7 >= 0
}
func (__ractx *_ra385a340aCtx) _ra385a340aStep16() {
	__ractx.v8++
	__ractx.v6 = __ractx.v8
	__ractx.v5 = __ractx.v7 + 1
}
func (__ractx *_ra385a340aCtx) _ra385a340aThen15() {
	__ractx._ra385a340aStep16()
	panic(_ra385a340aLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra385a340aCtx) _ra385a340aIf13() {
	if __ractx._ra385a340aCond14() {
		__ractx._ra385a340aThen15()
	}
}
