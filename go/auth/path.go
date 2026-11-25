package auth

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func parsePath(path string) (result1 []string, result2 error) {
	__ractx := &_ra3a226d17Ctx{v0: path}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra3a226d17RecoverReturn(value)
	}()
	defer func() {
		_ra3a226d17RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra3a226d17Ctx struct {
	v0     string
	t1     []string
	t2     error
	v3     []string
	v4     string
	defers []func()
	t6     []string
	t7     string
}

func (__ractx *_ra3a226d17Ctx) _ra3a226d17Cond2() bool {
	return __ractx.v0 == ""
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Then3() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("path is empty")
		panic(_ra3a226d17Return)
	}
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17If1() {
	if __ractx._ra3a226d17Cond2() {
		__ractx._ra3a226d17Then3()
	}
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Cond5() bool {
	return !utf8.ValidString(__ractx.v0)
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Then6() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("not valid UTF-8")
		panic(_ra3a226d17Return)
	}
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17If4() {
	if __ractx._ra3a226d17Cond5() {
		__ractx._ra3a226d17Then6()
	}
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Cond8() bool {
	return strings.HasPrefix(__ractx.v0, "/") || strings.HasPrefix(__ractx.v0, `\`)
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Then9() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("not a world-root-relative path")
		panic(_ra3a226d17Return)
	}
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17If7() {
	if __ractx._ra3a226d17Cond8() {
		__ractx._ra3a226d17Then9()
	}
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Cond11() bool {
	return strings.HasSuffix(__ractx.v0, "/")
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Then12() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("has a trailing slash, so the path meaning is ambiguous")
		panic(_ra3a226d17Return)
	}
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17If10() {
	if __ractx._ra3a226d17Cond11() {
		__ractx._ra3a226d17Then12()
	}
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Cond14() bool {
	return strings.ContainsAny(__ractx.v0, `\:`)
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Then15() {
	{
		__ractx.t1, __ractx.t2 = nil,
			fmt.Errorf("contains a backslash or colon (path separator, volume label,"+
				" or alternate data stream); refusing to guess")
		panic(_ra3a226d17Return)
	}
}
