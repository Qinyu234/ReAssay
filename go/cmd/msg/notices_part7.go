package main

func validMountName(name string) (result1 bool) {
	__ractx := &_rafa78b9f3Ctx{v0: name}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rafa78b9f3RecoverReturn(value)
	}()
	defer func() {
		_rafa78b9f3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rafa78b9f3Ctx struct {
	v0     string
	t1     bool
	v2     rune
	defers []func()
	t4     string
}

func (__ractx *_rafa78b9f3Ctx) _rafa78b9f3Cond2() bool {
	return _raAny(func() bool {
		return __ractx.v0 == ""
	}, func() bool {
		return __ractx.v0 == "."
	}, func() bool {
		return __ractx.v0 == ".."
	})
}
func (__ractx *_rafa78b9f3Ctx) _rafa78b9f3Then3() {
	{
		__ractx.t1 = false
		panic(_rafa78b9f3Return)
	}
}
func (__ractx *_rafa78b9f3Ctx) _rafa78b9f3If1() {
	if __ractx._rafa78b9f3Cond2() {
		__ractx._rafa78b9f3Then3()
	}
}
func (__ractx *_rafa78b9f3Ctx) _rafa78b9f3RangeValue5() {
	__ractx.t4 = __ractx.v0
}
func (__ractx *_rafa78b9f3Ctx) _rafa78b9f3Case8() bool {
	return _rafa78b9f3Any(func() bool {
		return __ractx.v2 >= 'a' && __ractx.v2 <= 'z'
	}, func() bool {
		return __ractx.v2 >= 'A' && __ractx.v2 <= 'Z'
	}, func() bool {
		return __ractx.v2 >= '0' && __ractx.v2 <= '9'
	}, func() bool {
		return __ractx.v2 == '-'
	}, func() bool {
		return __ractx.v2 == '_'
	})
}
func (__ractx *_rafa78b9f3Ctx) _rafa78b9f3CaseBody9() {
}
func (__ractx *_rafa78b9f3Ctx) _rafa78b9f3SwitchDefault10() {
	{
		__ractx.t1 = false
		panic(_rafa78b9f3Return)
	}
}
func (__ractx *_rafa78b9f3Ctx) _rafa78b9f3Case11() {
	if __ractx._rafa78b9f3Case8() {
		__ractx._rafa78b9f3CaseBody9()
		return
	} else {
		__ractx._rafa78b9f3SwitchDefault10()
	}
}
func (__ractx *_rafa78b9f3Ctx) _rafa78b9f3Switch7() {
	__ractx._rafa78b9f3Case11()
}
func (__ractx *_rafa78b9f3Ctx) _rafa78b9f3Loop6() {
	__ractx._rafa78b9f3Switch7()
}
func (__ractx *_rafa78b9f3Ctx) _rafa78b9f3Range4() {
	__ractx._rafa78b9f3RangeValue5()
	for _, __ractx.v2 = range __ractx.t4 {
		if _rafa78b9f3RunLoop(1, func() {
			__ractx._rafa78b9f3Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_rafa78b9f3Ctx) execute() {
	__ractx._rafa78b9f3If1()
	__ractx._rafa78b9f3Range4()
	{
		__ractx.t1 = true
		panic(_rafa78b9f3Return)
	}
}

var _rafa78b9f3Return = &struct{}{}
