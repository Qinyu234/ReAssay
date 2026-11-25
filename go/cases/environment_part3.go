package cases

import (
	"runtime"
	"strings"
)

func _rad13ea11dLoopMatches(signal _rad13ea11dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad13ea11dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad13ea11dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func setEnv(values map[string]string, key, value string) {
	__ractx := &_ra2c304792Ctx{v0: values, v1: key, v2: value}
	defer func() {
		value := recover()
		_ra2c304792RecoverReturn(value)
	}()
	defer func() {
		_ra2c304792RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2c304792Ctx struct {
	v0     map[string]string
	v1     string
	v2     string
	v3     func(existing string) bool
	v4     string
	defers []func()
	t6     map[string]string
}

func (__ractx *_ra2c304792Ctx) _ra2c304792Step1() {
	__ractx.v3 = func(existing string) bool {
		return runtime.GOOS == "windows" && strings.EqualFold(existing, __ractx.v1)
	}
}
func (__ractx *_ra2c304792Ctx) _ra2c304792RangeValue3() {
	__ractx.t6 = __ractx.v0
}
func (__ractx *_ra2c304792Ctx) _ra2c304792Cond6() bool {
	return __ractx.v4 == __ractx.v1 || __ractx.v3(__ractx.v4)
}
func (__ractx *_ra2c304792Ctx) _ra2c304792Step8() {
	delete(__ractx.v0, __ractx.v4)
}
func (__ractx *_ra2c304792Ctx) _ra2c304792Then7() {
	__ractx._ra2c304792Step8()
}
func (__ractx *_ra2c304792Ctx) _ra2c304792If5() {
	if __ractx._ra2c304792Cond6() {
		__ractx._ra2c304792Then7()
	}
}
func (__ractx *_ra2c304792Ctx) _ra2c304792Loop4() {
	__ractx._ra2c304792If5()
}
func (__ractx *_ra2c304792Ctx) _ra2c304792Range2() {
	__ractx._ra2c304792RangeValue3()
	for __ractx.v4 = range __ractx.t6 {
		if _ra2c304792RunLoop(1, func() {
			__ractx._ra2c304792Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra2c304792Ctx) _ra2c304792Step9() {
	__ractx.v0[__ractx.v1] = __ractx.v2
}
func (__ractx *_ra2c304792Ctx) execute() {
	__ractx._ra2c304792Step1()
	__ractx._ra2c304792Range2()
	__ractx._ra2c304792Step9()
}

var _ra2c304792Return = &struct{}{}

type _ra2c304792Loop struct {
	id        int
	breakLoop bool
}

func _ra2c304792RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
