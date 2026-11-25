package world

import (
	"fmt"
	"io/fs"
	"os"
	"strings"
	"unicode/utf8"
)

func caseCollision(requested, actual string) error {
	if actual == "" {
		actual = "<unknown>"
	}
	return fmt.Errorf("%w: %w: %q differs only by case from existing %q",
		fs.ErrNotExist, ErrCaseCollision, requested, actual)
}
func linkError(part string) error {
	return fmt.Errorf("%w: symlinks and junctions are outside the world: %q", ErrEscapes, part)
}
func isLinkMode(mode os.FileMode) bool {
	return mode&os.ModeSymlink != 0 || mode&os.ModeIrregular != 0
}
func isLinkInfo(info os.FileInfo) bool {
	return isLinkMode(info.Mode())
}
func ValidSegment(part string) bool {
	return validSegment(part)
}
func validSegment(part string) (result1 bool) {
	__ractx := &_ra4d5f40ecCtx{v0: part}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra4d5f40ecRecoverReturn(value)
	}()
	defer func() {
		_ra4d5f40ecRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra4d5f40ecCtx struct {
	v0     string
	t1     bool
	defers []func()
}

func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecCond2() bool {
	return _raAny(func() bool {
		return __ractx.v0 == ""
	}, func() bool {
		return __ractx.v0 == "."
	}, func() bool {
		return __ractx.v0 == ".."
	})
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecThen3() {
	{
		__ractx.t1 = false
		panic(_ra4d5f40ecReturn)
	}
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecIf1() {
	if __ractx._ra4d5f40ecCond2() {
		__ractx._ra4d5f40ecThen3()
	}
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecCond5() bool {
	return strings.HasPrefix(__ractx.v0, ".")
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecThen6() {
	{
		__ractx.t1 = false
		panic(_ra4d5f40ecReturn)
	}
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecIf4() {
	if __ractx._ra4d5f40ecCond5() {
		__ractx._ra4d5f40ecThen6()
	}
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecCond8() bool {
	return strings.ContainsAny(__ractx.v0, `\/:`)
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecThen9() {
	{
		__ractx.t1 = false
		panic(_ra4d5f40ecReturn)
	}
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecIf7() {
	if __ractx._ra4d5f40ecCond8() {
		__ractx._ra4d5f40ecThen9()
	}
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecCond11() bool {
	return !utf8.ValidString(__ractx.v0)
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecThen12() {
	{
		__ractx.t1 = false
		panic(_ra4d5f40ecReturn)
	}
}
func (__ractx *_ra4d5f40ecCtx) _ra4d5f40ecIf10() {
	if __ractx._ra4d5f40ecCond11() {
		__ractx._ra4d5f40ecThen12()
	}
}
