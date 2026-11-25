package auth

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func parsePattern(pattern string) (result1 []string, result2 bool) {
	__ractx := &_raa435496eCtx{v0: pattern}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_raa435496eRecoverReturn(value)
	}()
	defer func() {
		_raa435496eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa435496eCtx struct {
	v0     string
	t1     []string
	t2     bool
	v3     []string
	v4     string
	defers []func()
	t6     []string
}

func (__ractx *_raa435496eCtx) _raa435496eCond2() bool {
	return __ractx.v0 == "" || !utf8.ValidString(__ractx.v0)
}
func (__ractx *_raa435496eCtx) _raa435496eThen3() {
	{
		__ractx.t1, __ractx.t2 = nil, false
		panic(_raa435496eReturn)
	}
}
func (__ractx *_raa435496eCtx) _raa435496eIf1() {
	if __ractx._raa435496eCond2() {
		__ractx._raa435496eThen3()
	}
}
func (__ractx *_raa435496eCtx) _raa435496eCond5() bool {
	return strings.HasPrefix(__ractx.v0, "/") || strings.HasSuffix(__ractx.v0, "/")
}
func (__ractx *_raa435496eCtx) _raa435496eThen6() {
	{
		__ractx.t1, __ractx.t2 = nil, false
		panic(_raa435496eReturn)
	}
}
func (__ractx *_raa435496eCtx) _raa435496eIf4() {
	if __ractx._raa435496eCond5() {
		__ractx._raa435496eThen6()
	}
}
func (__ractx *_raa435496eCtx) _raa435496eCond8() bool {
	return strings.ContainsAny(__ractx.v0, `\:`)
}
func (__ractx *_raa435496eCtx) _raa435496eThen9() {
	{
		__ractx.t1, __ractx.t2 = nil, false
		panic(_raa435496eReturn)
	}
}
func (__ractx *_raa435496eCtx) _raa435496eIf7() {
	if __ractx._raa435496eCond8() {
		__ractx._raa435496eThen9()
	}
}
func (__ractx *_raa435496eCtx) _raa435496eCond11() bool {
	return strings.IndexFunc(__ractx.v0, unicode.IsControl) >= 0
}
func (__ractx *_raa435496eCtx) _raa435496eThen12() {
	{
		__ractx.t1, __ractx.t2 = nil, false
		panic(_raa435496eReturn)
	}
}
func (__ractx *_raa435496eCtx) _raa435496eIf10() {
	if __ractx._raa435496eCond11() {
		__ractx._raa435496eThen12()
	}
}
func (__ractx *_raa435496eCtx) _raa435496eStep13() {
	__ractx.v3 = strings.Split(__ractx.v0, "/")
}
func (__ractx *_raa435496eCtx) _raa435496eRangeValue15() {
	__ractx.t6 = __ractx.v3
}
func (__ractx *_raa435496eCtx) _raa435496eCond18() bool {
	return _raAny(func() bool {
		return __ractx.v4 == ""
	}, func() bool {
		return __ractx.v4 == "."
	}, func() bool {
		return __ractx.v4 == ".."
	})
}
