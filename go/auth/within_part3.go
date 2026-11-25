package auth

import "fmt"

func _ra6ea9ed98Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func execWithin(child, parent []string) (result1 error) {
	__ractx := &_ra7849ab5cCtx{v0: child, v1: parent}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra7849ab5cRecoverReturn(value)
	}()
	defer func() {
		_ra7849ab5cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra7849ab5cCtx struct {
	v0     []string
	v1     []string
	t2     error
	v3     string
	defers []func()
	t5     []string
}

func (__ractx *_ra7849ab5cCtx) _ra7849ab5cRangeValue2() {
	__ractx.t5 = __ractx.v0
}
func (__ractx *_ra7849ab5cCtx) _ra7849ab5cCond5() bool {
	return !validExecName(__ractx.v3)
}
func (__ractx *_ra7849ab5cCtx) _ra7849ab5cThen6() {
	{
		__ractx.t2 = fmt.Errorf("invalid rights: program name %q in exec rights must be a bar"+
			"e name with no path separators", __ractx.v3)
		panic(_ra7849ab5cReturn)
	}
}
func (__ractx *_ra7849ab5cCtx) _ra7849ab5cIf4() {
	if __ractx._ra7849ab5cCond5() {
		__ractx._ra7849ab5cThen6()
	}
}
func (__ractx *_ra7849ab5cCtx) _ra7849ab5cCond8() bool {
	return !containsString(__ractx.v1, __ractx.v3)
}
func (__ractx *_ra7849ab5cCtx) _ra7849ab5cThen9() {
	{
		__ractx.t2 = fmt.Errorf("permission escalation: program %q is not in the parent's executable list %s",
			__ractx.v3, formatList(__ractx.v1))
		panic(_ra7849ab5cReturn)
	}
}
func (__ractx *_ra7849ab5cCtx) _ra7849ab5cIf7() {
	if __ractx._ra7849ab5cCond8() {
		__ractx._ra7849ab5cThen9()
	}
}
func (__ractx *_ra7849ab5cCtx) _ra7849ab5cLoop3() {
	__ractx._ra7849ab5cIf4()
	__ractx._ra7849ab5cIf7()
}
func (__ractx *_ra7849ab5cCtx) _ra7849ab5cRange1() {
	__ractx._ra7849ab5cRangeValue2()
	for _, __ractx.v3 = range __ractx.t5 {
		if _ra7849ab5cRunLoop(1, func() {
			__ractx._ra7849ab5cLoop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra7849ab5cCtx) execute() {
	__ractx._ra7849ab5cRange1()
	{
		__ractx.t2 = nil
		panic(_ra7849ab5cReturn)
	}
}

var _ra7849ab5cReturn = &struct{}{}

type _ra7849ab5cLoop struct {
	id        int
	breakLoop bool
}

func _ra7849ab5cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
