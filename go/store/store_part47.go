package store

import (
	"os"
	"path/filepath"
)

func _ra89fc7105All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra89fc7105Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func Root(dir string) (result1 string) {
	__ractx := &_rade12cdf0Ctx{v0: dir}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rade12cdf0RecoverReturn(value)
	}()
	defer func() {
		_rade12cdf0RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rade12cdf0Ctx struct {
	v0     string
	t1     string
	v2     string
	v3     error
	v4     string
	v5     error
	v6     string
	defers []func()
}

func (__ractx *_rade12cdf0Ctx) _rade12cdf0Cond2() bool {
	return __ractx.v0 == ""
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0Cond5() bool {
	return __ractx.v3 == nil
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0IfInit6() {
	__ractx.v2, __ractx.v3 = os.Getwd()
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0Step8() {
	__ractx.v0 = __ractx.v2
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0Then7() {
	__ractx._rade12cdf0Step8()
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0If4() {
	__ractx._rade12cdf0IfInit6()
	if __ractx._rade12cdf0Cond5() {
		__ractx._rade12cdf0Then7()
	}
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0Then3() {
	__ractx._rade12cdf0If4()
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0If1() {
	if __ractx._rade12cdf0Cond2() {
		__ractx._rade12cdf0Then3()
	}
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0Step9() {
	__ractx.v4 = __ractx.v0
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0Cond13() bool {
	return __ractx.v5 == nil
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0IfInit14() {
	_, __ractx.v5 = os.Stat(filepath.Join(__ractx.v0, ".env"))
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0Then15() {
	{
		__ractx.t1 = __ractx.v0
		panic(_rade12cdf0Return)
	}
}
func (__ractx *_rade12cdf0Ctx) _rade12cdf0If12() {
	__ractx._rade12cdf0IfInit14()
	if __ractx._rade12cdf0Cond13() {
		__ractx._rade12cdf0Then15()
	}
}
