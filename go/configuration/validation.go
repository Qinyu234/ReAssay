package configuration

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func validateName(name string) (result1 error) {
	__ractx := &_rab88d1428Ctx{v0: name}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rab88d1428RecoverReturn(value)
	}()
	defer func() {
		_rab88d1428RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab88d1428Ctx struct {
	v0     string
	t1     error
	v2     rune
	defers []func()
	t4     string
}

func (__ractx *_rab88d1428Ctx) _rab88d1428Cond2() bool {
	return strings.TrimSpace(__ractx.v0) == ""
}
func (__ractx *_rab88d1428Ctx) _rab88d1428Then3() {
	{
		__ractx.t1 = &ValidationError{Field: "name", Reason: "must not be empty"}
		panic(_rab88d1428Return)
	}
}
func (__ractx *_rab88d1428Ctx) _rab88d1428If1() {
	if __ractx._rab88d1428Cond2() {
		__ractx._rab88d1428Then3()
	}
}
func (__ractx *_rab88d1428Ctx) _rab88d1428Cond5() bool {
	return utf8.RuneCountInString(__ractx.v0) > 80
}
func (__ractx *_rab88d1428Ctx) _rab88d1428Then6() {
	{
		__ractx.t1 = &ValidationError{Field: "name", Reason: "must be at most 80 characters"}
		panic(_rab88d1428Return)
	}
}
func (__ractx *_rab88d1428Ctx) _rab88d1428If4() {
	if __ractx._rab88d1428Cond5() {
		__ractx._rab88d1428Then6()
	}
}
func (__ractx *_rab88d1428Ctx) _rab88d1428RangeValue8() {
	__ractx.t4 = __ractx.v0
}
func (__ractx *_rab88d1428Ctx) _rab88d1428Cond11() bool {
	return unicode.IsControl(__ractx.v2)
}
func (__ractx *_rab88d1428Ctx) _rab88d1428Then12() {
	{
		__ractx.t1 = &ValidationError{Field: "name", Reason: "must not contain control characters"}
		panic(_rab88d1428Return)
	}
}
func (__ractx *_rab88d1428Ctx) _rab88d1428If10() {
	if __ractx._rab88d1428Cond11() {
		__ractx._rab88d1428Then12()
	}
}
func (__ractx *_rab88d1428Ctx) _rab88d1428Loop9() {
	__ractx._rab88d1428If10()
}
func (__ractx *_rab88d1428Ctx) _rab88d1428Range7() {
	__ractx._rab88d1428RangeValue8()
	for _, __ractx.v2 = range __ractx.t4 {
		if _rab88d1428RunLoop(1, func() {
			__ractx._rab88d1428Loop9()
		}) {
			return
		}
	}
}
func (__ractx *_rab88d1428Ctx) execute() {
	__ractx._rab88d1428If1()
	__ractx._rab88d1428If4()
	__ractx._rab88d1428Range7()
	{
		__ractx.t1 = nil
		panic(_rab88d1428Return)
	}
}

var _rab88d1428Return = &struct{}{}

type _rab88d1428Loop struct {
	id        int
	breakLoop bool
}
