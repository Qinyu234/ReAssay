package bash

import "strings"

func globMatch(pattern, path string) bool {
	return matchFrom(strings.Split(pattern, "/"), strings.Split(path, "/"))
}
func matchFrom(pattern, path []string) (result1 bool) {
	__ractx := &_raab560538Ctx{v0: pattern, v1: path}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_raab560538RecoverReturn(value)
	}()
	defer func() {
		_raab560538RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raab560538Ctx struct {
	v0     []string
	v1     []string
	t2     bool
	v3     string
	v4     int
	defers []func()
}

func (__ractx *_raab560538Ctx) _raab560538Cond2() bool {
	return len(__ractx.v0) > 0
}
func (__ractx *_raab560538Ctx) _raab560538Step4() {
	__ractx.v3 = __ractx.v0[0]
}
func (__ractx *_raab560538Ctx) _raab560538Cond6() bool {
	return __ractx.v3 == "**"
}
func (__ractx *_raab560538Ctx) _raab560538Cond9() bool {
	return len(__ractx.v0) == 1
}
func (__ractx *_raab560538Ctx) _raab560538Then10() {
	{
		__ractx.t2 = true
		panic(_raab560538Return)
	}
}
func (__ractx *_raab560538Ctx) _raab560538If8() {
	if __ractx._raab560538Cond9() {
		__ractx._raab560538Then10()
	}
}
func (__ractx *_raab560538Ctx) _raab560538Init12() {
	__ractx.v4 = 0
}
func (__ractx *_raab560538Ctx) _raab560538Cond13() bool {
	return __ractx.v4 <= len(__ractx.v1)
}
func (__ractx *_raab560538Ctx) _raab560538Cond16() bool {
	return matchFrom(__ractx.v0[1:], __ractx.v1[__ractx.v4:])
}
func (__ractx *_raab560538Ctx) _raab560538Then17() {
	{
		__ractx.t2 = true
		panic(_raab560538Return)
	}
}
func (__ractx *_raab560538Ctx) _raab560538If15() {
	if __ractx._raab560538Cond16() {
		__ractx._raab560538Then17()
	}
}
func (__ractx *_raab560538Ctx) _raab560538Loop14() {
	__ractx._raab560538If15()
}
func (__ractx *_raab560538Ctx) _raab560538Post18() {
	__ractx.v4++
}
func (__ractx *_raab560538Ctx) _raab560538For11() {
	__ractx._raab560538Init12()
	for __ractx._raab560538Cond13() {
		if _raab560538RunLoop(2, func() {
			__ractx._raab560538Loop14()
		}) {
			return
		}
		__ractx._raab560538Post18()
	}
}
func (__ractx *_raab560538Ctx) _raab560538Then7() {
	__ractx._raab560538If8()
	__ractx._raab560538For11()
	{
		__ractx.t2 = false
		panic(_raab560538Return)
	}
}
