package world

import (
	"errors"
	"strings"
	"testing"
)

func requireIrreversibleEffect(t *testing.T, err error, wants ...string) {
	__ractx := &_ra4c988683Ctx{v0: t, v1: err, v2: wants}
	defer func() {
		value := recover()
		_ra4c988683RecoverReturn(value)
	}()
	defer func() {
		_ra4c988683RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra4c988683Ctx struct {
	v0     *testing.T
	v1     error
	v2     []string
	v3     ErrIrreversible
	v4     string
	defers []func()
	t6     []string
}

func (__ractx *_ra4c988683Ctx) _ra4c988683Step1() {
	__ractx.v0.Helper()
}
func (__ractx *_ra4c988683Ctx) _ra4c988683Cond3() bool {
	return !errors.As(__ractx.v1, &__ractx.v3)
}
func (__ractx *_ra4c988683Ctx) _ra4c988683Step5() {
	__ractx.v0.Fatalf("error type = %T, want ErrIrreversible: %v", __ractx.v1, __ractx.v1)
}
func (__ractx *_ra4c988683Ctx) _ra4c988683Then4() {
	__ractx._ra4c988683Step5()
}
func (__ractx *_ra4c988683Ctx) _ra4c988683If2() {
	if __ractx._ra4c988683Cond3() {
		__ractx._ra4c988683Then4()
	}
}
func (__ractx *_ra4c988683Ctx) _ra4c988683RangeValue7() {
	__ractx.t6 = __ractx.v2
}
func (__ractx *_ra4c988683Ctx) _ra4c988683Cond10() bool {
	return !strings.Contains(__ractx.v1.Error(), __ractx.v4)
}
func (__ractx *_ra4c988683Ctx) _ra4c988683Step12() {
	__ractx.v0.Fatalf("rejection message is missing %q:\n%s", __ractx.v4, __ractx.v1)
}
func (__ractx *_ra4c988683Ctx) _ra4c988683Then11() {
	__ractx._ra4c988683Step12()
}
func (__ractx *_ra4c988683Ctx) _ra4c988683If9() {
	if __ractx._ra4c988683Cond10() {
		__ractx._ra4c988683Then11()
	}
}
func (__ractx *_ra4c988683Ctx) _ra4c988683Loop8() {
	__ractx._ra4c988683If9()
}
func (__ractx *_ra4c988683Ctx) _ra4c988683Range6() {
	__ractx._ra4c988683RangeValue7()
	for _, __ractx.v4 = range __ractx.t6 {
		if _ra4c988683RunLoop(1, func() {
			__ractx._ra4c988683Loop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra4c988683Ctx) execute() {
	__ractx._ra4c988683Step1()
	{
		__ractx.v3 = *new(ErrIrreversible)
	}
	__ractx._ra4c988683If2()
	__ractx._ra4c988683Range6()
}

var _ra4c988683Return = &struct{}{}

type _ra4c988683Loop struct {
	id        int
	breakLoop bool
}

func _ra4c988683RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
