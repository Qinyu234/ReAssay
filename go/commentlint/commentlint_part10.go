package commentlint

func (__ractx *_ra5a306602Ctx) _ra5a306602Cond17() bool {
	return _raAny(func() bool {
		return __ractx.v10 < 0
	}, func() bool {
		return __ractx.v11 > len(__ractx.v1)
	}, func() bool {
		return __ractx.v10 >= __ractx.v11
	})
}
func (__ractx *_ra5a306602Ctx) _ra5a306602Then18() {
	panic(_ra5a306602Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra5a306602Ctx) _ra5a306602If16() {
	if __ractx._ra5a306602Cond17() {
		__ractx._ra5a306602Then18()
	}
}
func (__ractx *_ra5a306602Ctx) _ra5a306602Step19() {
	__ractx.v12 = string(__ractx.v1[__ractx.v10:__ractx.v11])
}
func (__ractx *_ra5a306602Ctx) _ra5a306602Step20() {
	__ractx.v13 = __ractx.v4.Position(__ractx.v9.Pos())
}
func (__ractx *_ra5a306602Ctx) _ra5a306602Step21() {
	__ractx.v8 = append(__ractx.v8, Finding{Path: __ractx.v0,
		Line: __ractx.v13.Line, Column: __ractx.v13.Column, Text: cleanText(__ractx.v12)})
}
func (__ractx *_ra5a306602Ctx) _ra5a306602Loop13() {
	__ractx._ra5a306602Step14()
	__ractx._ra5a306602Step15()
	__ractx._ra5a306602If16()
	__ractx._ra5a306602Step19()
	__ractx._ra5a306602Step20()
	__ractx._ra5a306602Step21()
}
func (__ractx *_ra5a306602Ctx) _ra5a306602Range11() {
	__ractx._ra5a306602RangeValue12()
	for _, __ractx.v9 = range __ractx.t15 {
		if _ra5a306602RunLoop(1, func() {
			__ractx._ra5a306602Loop13()
		}) {
			return
		}
	}
}
func (__ractx *_ra5a306602Ctx) execute() {
	__ractx._ra5a306602Step1()
	__ractx._ra5a306602Step2()
	__ractx._ra5a306602If3()
	__ractx._ra5a306602Step6()
	__ractx._ra5a306602If7()
	__ractx._ra5a306602Step10()
	__ractx._ra5a306602Range11()
	{
		__ractx.t2, __ractx.t3 = __ractx.v8, nil
		panic(_ra5a306602Return)
	}
}

var _ra5a306602Return = &struct{}{}

type _ra5a306602Loop struct {
	id        int
	breakLoop bool
}

func _ra5a306602RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5a306602RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5a306602Return {
		panic(value)
	}
}
func _ra5a306602RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5a306602RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5a306602RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5a306602Loop)
	if !_ra5a306602LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
