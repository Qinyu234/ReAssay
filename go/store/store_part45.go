package store

import "strings"

func ProjectKey(cwd string) (result1 string) {
	__ractx := &_ra89fc7105Ctx{v0: cwd}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra89fc7105RecoverReturn(value)
	}()
	defer func() {
		_ra89fc7105RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra89fc7105Ctx struct {
	v0     string
	t1     string
	v2     strings.Builder
	v3     bool
	v4     rune
	defers []func()
	t6     string
	t7     rune
}

func (__ractx *_ra89fc7105Ctx) _ra89fc7105Step1() {
	__ractx.v0 = strings.Trim(__ractx.v0, `/\`)
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105Step2() {
	__ractx.v2.WriteString("--")
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105Step3() {
	__ractx.v3 = false
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105RangeValue5() {
	__ractx.t6 = __ractx.v0
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105Case8() bool {
	return _ra89fc7105Any(func() bool {
		return __ractx.t7 == '/'
	}, func() bool {
		return __ractx.t7 == '\\'
	}, func() bool {
		return __ractx.t7 == ':'
	})
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105Cond11() bool {
	return !__ractx.v3
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105Step13() {
	__ractx.v2.WriteByte('-')
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105Then12() {
	__ractx._ra89fc7105Step13()
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105If10() {
	if __ractx._ra89fc7105Cond11() {
		__ractx._ra89fc7105Then12()
	}
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105Step14() {
	__ractx.v3 = true
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105CaseBody9() {
	__ractx._ra89fc7105If10()
	__ractx._ra89fc7105Step14()
	panic(_ra89fc7105Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105SwitchEnd15() {
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105Case16() {
	if __ractx._ra89fc7105Case8() {
		__ractx._ra89fc7105CaseBody9()
		return
	} else {
		__ractx._ra89fc7105SwitchEnd15()
	}
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105Switch7() {
	__ractx.t7 = __ractx.v4
	__ractx._ra89fc7105Case16()
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105Step17() {
	__ractx.v3 = false
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105Cond19() bool {
	return _raAny(func() bool {
		return __ractx.v4 >= 'a' && __ractx.v4 <= 'z'
	}, func() bool {
		return __ractx.v4 >=
			'A' && __ractx.v4 <= 'Z'
	}, func() bool {
		return __ractx.v4 >= '0' && __ractx.v4 <=
			'9'
	}, func() bool {
		return __ractx.v4 == '.'
	}, func() bool {
		return __ractx.v4 == '_'
	}, func() bool {
		return __ractx.v4 == '-'
	})
}
