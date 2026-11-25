package bash

func _raab560538Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func segmentMatch(pattern, segment string) (result1 bool) {
	__ractx := &_rab5f0f485Ctx{v0: pattern, v1: segment}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rab5f0f485RecoverReturn(value)
	}()
	defer func() {
		_rab5f0f485RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab5f0f485Ctx struct {
	v0     string
	v1     string
	t2     bool
	v3     int
	v4     int
	v5     int
	v6     int
	defers []func()
}

func (__ractx *_rab5f0f485Ctx) _rab5f0f485Step1() {
	__ractx.v3 = -1
	__ractx.v5, __ractx.v6 = 0, 0
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485Cond3() bool {
	return __ractx.v6 < len(__ractx.v1)
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485Cond6() bool {
	return __ractx.v5 < len(__ractx.v0) && (__ractx.v0[__ractx.v5] ==
		'?' || __ractx.v0[__ractx.v5] == __ractx.v1[__ractx.v6])
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485Step8() {
	__ractx.v5++
	__ractx.v6++
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485Then7() {
	__ractx._rab5f0f485Step8()
	panic(_rab5f0f485Loop{id: 1, breakLoop: false})
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485If5() {
	if __ractx._rab5f0f485Cond6() {
		__ractx._rab5f0f485Then7()
	}
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485Cond10() bool {
	return __ractx.v5 < len(__ractx.v0) && __ractx.v0[__ractx.v5] == '*'
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485Step12() {
	__ractx.v3, __ractx.v4 = __ractx.v5, __ractx.v6
	__ractx.v5++
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485Then11() {
	__ractx._rab5f0f485Step12()
	panic(_rab5f0f485Loop{id: 1, breakLoop: false})
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485If9() {
	if __ractx._rab5f0f485Cond10() {
		__ractx._rab5f0f485Then11()
	}
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485Cond14() bool {
	return __ractx.v3 >= 0
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485Step16() {
	__ractx.v5 = __ractx.v3 + 1
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485Step17() {
	__ractx.v4++
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485Step18() {
	__ractx.v6 = __ractx.v4
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485Then15() {
	__ractx._rab5f0f485Step16()
	__ractx._rab5f0f485Step17()
	__ractx._rab5f0f485Step18()
	panic(_rab5f0f485Loop{id: 1, breakLoop: false})
}
