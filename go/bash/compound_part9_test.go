package bash

import (
	"strings"
	"testing"
)

func TestNestingDepthIsCapped(t *testing.T) {
	__ractx := &_ra85292f6fCtx{v0: t}
	defer func() {
		value := recover()
		_ra85292f6fRecoverReturn(value)
	}()
	defer func() {
		_ra85292f6fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra85292f6fCtx struct {
	v0     *testing.T
	v1     func(levels int) string
	v2     error
	v3     error
	defers []func()
}

func (__ractx *_ra85292f6fCtx) _ra85292f6fStep1() {
	__ractx.v1 = func(levels int) string {
		return strings.Repeat("(", levels) + "echo x" + strings.Repeat(")", levels)
	}
}
func (__ractx *_ra85292f6fCtx) _ra85292f6fCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra85292f6fCtx) _ra85292f6fIfInit4() {
	_, __ractx.v2 = ParseScript(__ractx.v1(maxNesting))
}
func (__ractx *_ra85292f6fCtx) _ra85292f6fStep6() {
	__ractx.v0.Fatalf("depth %d should parse: %v", maxNesting, __ractx.v2)
}
func (__ractx *_ra85292f6fCtx) _ra85292f6fThen5() {
	__ractx._ra85292f6fStep6()
}
func (__ractx *_ra85292f6fCtx) _ra85292f6fIf2() {
	__ractx._ra85292f6fIfInit4()
	if __ractx._ra85292f6fCond3() {
		__ractx._ra85292f6fThen5()
	}
}
func (__ractx *_ra85292f6fCtx) _ra85292f6fStep7() {
	_, __ractx.v3 = ParseScript(__ractx.v1(maxNesting + 1))
}
func (__ractx *_ra85292f6fCtx) _ra85292f6fCond9() bool {
	return __ractx.v3 == nil || !strings.Contains(__ractx.v3.Error(), "nesting depth exceeds")
}
func (__ractx *_ra85292f6fCtx) _ra85292f6fStep11() {
	__ractx.v0.Fatalf("depth %d error = %v", maxNesting+1, __ractx.v3)
}
func (__ractx *_ra85292f6fCtx) _ra85292f6fThen10() {
	__ractx._ra85292f6fStep11()
}
func (__ractx *_ra85292f6fCtx) _ra85292f6fIf8() {
	if __ractx._ra85292f6fCond9() {
		__ractx._ra85292f6fThen10()
	}
}
func (__ractx *_ra85292f6fCtx) execute() {
	__ractx._ra85292f6fStep1()
	__ractx._ra85292f6fIf2()
	__ractx._ra85292f6fStep7()
	__ractx._ra85292f6fIf8()
}

var _ra85292f6fReturn = &struct{}{}

type _ra85292f6fLoop struct {
	id        int
	breakLoop bool
}

func _ra85292f6fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra85292f6fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra85292f6fReturn {
		panic(value)
	}
}
