package cases

import (
	"fmt"
	"strings"
)

var allowedPrograms = map[string]map[string]bool{LanguageRust: {"cargo": true},
	LanguageGo: {"go": true}, LanguageTS: {"node": true,
		"tsc": true}, LanguagePy: {"uv": true}, LanguageJava: {"javac": true, "java": true}}

func validateArgv(id, name string, argv []string) (result1 error) {
	__ractx := &_ra8487db7aCtx{v0: id, v1: name, v2: argv}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra8487db7aRecoverReturn(value)
	}()
	defer func() {
		_ra8487db7aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8487db7aCtx struct {
	v0     string
	v1     string
	v2     []string
	t3     error
	v4     string
	v5     string
	defers []func()
	t7     []string
}

func (__ractx *_ra8487db7aCtx) _ra8487db7aCond2() bool {
	return len(__ractx.v2) == 0
}
func (__ractx *_ra8487db7aCtx) _ra8487db7aThen3() {
	{
		__ractx.t3 = fmt.Errorf("%s: %s has an empty argv", __ractx.v0, __ractx.v1)
		panic(_ra8487db7aReturn)
	}
}
func (__ractx *_ra8487db7aCtx) _ra8487db7aIf1() {
	if __ractx._ra8487db7aCond2() {
		__ractx._ra8487db7aThen3()
	}
}
func (__ractx *_ra8487db7aCtx) _ra8487db7aStep4() {
	__ractx.v4 = __ractx.v2[0]
}
func (__ractx *_ra8487db7aCtx) _ra8487db7aCond6() bool {
	return !slugRE.MatchString(__ractx.v4)
}
func (__ractx *_ra8487db7aCtx) _ra8487db7aThen7() {
	{
		__ractx.t3 = fmt.Errorf("%s: %s must use a PATH program, got %q", __ractx.v0, __ractx.v1, __ractx.v4)
		panic(_ra8487db7aReturn)
	}
}
func (__ractx *_ra8487db7aCtx) _ra8487db7aIf5() {
	if __ractx._ra8487db7aCond6() {
		__ractx._ra8487db7aThen7()
	}
}
func (__ractx *_ra8487db7aCtx) _ra8487db7aCond9() bool {
	return !allowedPrograms[idProgramLanguage(__ractx.v0)][__ractx.v4]
}
func (__ractx *_ra8487db7aCtx) _ra8487db7aThen10() {
	{
		__ractx.t3 = fmt.Errorf("%s: %s uses disallowed program %q", __ractx.v0, __ractx.v1, __ractx.v4)
		panic(_ra8487db7aReturn)
	}
}
func (__ractx *_ra8487db7aCtx) _ra8487db7aIf8() {
	if __ractx._ra8487db7aCond9() {
		__ractx._ra8487db7aThen10()
	}
}
func (__ractx *_ra8487db7aCtx) _ra8487db7aRangeValue12() {
	__ractx.t7 = __ractx.v2[1:]
}
func (__ractx *_ra8487db7aCtx) _ra8487db7aCond15() bool {
	return strings.ContainsAny(__ractx.v5, "\x00\r\n|&<>")
}
func (__ractx *_ra8487db7aCtx) _ra8487db7aThen16() {
	{
		__ractx.t3 = fmt.Errorf("%s: %s has unsafe argument %q", __ractx.v0, __ractx.v1, __ractx.v5)
		panic(_ra8487db7aReturn)
	}
}
func (__ractx *_ra8487db7aCtx) _ra8487db7aIf14() {
	if __ractx._ra8487db7aCond15() {
		__ractx._ra8487db7aThen16()
	}
}
