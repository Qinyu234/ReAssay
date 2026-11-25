package perm

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func normalizePrefix(prefix string) (result1 string, result2 error) {
	__ractx := &_rae9a04ca6Ctx{v0: prefix}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_rae9a04ca6RecoverReturn(value)
	}()
	defer func() {
		_rae9a04ca6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rae9a04ca6Ctx struct {
	v0     string
	t1     string
	t2     error
	v3     string
	v4     []string
	v5     string
	defers []func()
	t7     []string
	t8     string
}

func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Cond2() bool {
	return __ractx.v0 == ""
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Then3() {
	{
		__ractx.t1, __ractx.t2 = "", nil
		panic(_rae9a04ca6Return)
	}
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6If1() {
	if __ractx._rae9a04ca6Cond2() {
		__ractx._rae9a04ca6Then3()
	}
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Cond5() bool {
	return !utf8.ValidString(__ractx.v0)
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Then6() {
	{
		__ractx.t1, __ractx.t2 = "", fmt.Errorf("invalid scope: the path prefix is not valid UTF-8")
		panic(_rae9a04ca6Return)
	}
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6If4() {
	if __ractx._rae9a04ca6Cond5() {
		__ractx._rae9a04ca6Then6()
	}
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Cond8() bool {
	return strings.HasPrefix(__ractx.v0, "/")
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Then9() {
	{
		__ractx.t1, __ractx.t2 = "",
			fmt.Errorf("invalid scope: the path prefix %q must be relative to the world root", __ractx.v0)
		panic(_rae9a04ca6Return)
	}
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6If7() {
	if __ractx._rae9a04ca6Cond8() {
		__ractx._rae9a04ca6Then9()
	}
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Cond11() bool {
	return strings.ContainsAny(__ractx.v0, `\:`)
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Then12() {
	{
		__ractx.t1, __ractx.t2 = "",
			fmt.Errorf("invalid scope: the path prefix %q must not contain backslashes or colons", __ractx.v0)
		panic(_rae9a04ca6Return)
	}
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6If10() {
	if __ractx._rae9a04ca6Cond11() {
		__ractx._rae9a04ca6Then12()
	}
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Cond14() bool {
	return strings.IndexFunc(__ractx.v0, unicode.IsControl) >= 0
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Then15() {
	{
		__ractx.t1, __ractx.t2 = "", fmt.Errorf("invalid scope: the path prefix %q contains control characters", __ractx.v0)
		panic(_rae9a04ca6Return)
	}
}
