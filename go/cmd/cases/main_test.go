package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestValidateCommand(t *testing.T) {
	__ractx := &_ra4dd5a425Ctx{v0: t}
	defer func() {
		value := recover()
		_ra4dd5a425RecoverReturn(value)
	}()
	defer func() {
		_ra4dd5a425RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra4dd5a425Ctx struct {
	v0     *testing.T
	v1     bytes.Buffer
	v2     bytes.Buffer
	v3     int
	defers []func()
}

func (__ractx *_ra4dd5a425Ctx) _ra4dd5a425Step1() {
	__ractx.v0.Setenv("REASSAY_RUN_CASES", "")
}
func (__ractx *_ra4dd5a425Ctx) _ra4dd5a425Step2() {
	__ractx.v3 = run([]string{"-dir", "../../cases/testdata", "-validate"}, &__ractx.v1, &__ractx.v2)
}
func (__ractx *_ra4dd5a425Ctx) _ra4dd5a425Cond4() bool {
	return __ractx.v3 != 0
}
func (__ractx *_ra4dd5a425Ctx) _ra4dd5a425Step6() {
	__ractx.v0.Fatalf("exit=%d stderr=%s", __ractx.v3, __ractx.v2.String())
}
func (__ractx *_ra4dd5a425Ctx) _ra4dd5a425Then5() {
	__ractx._ra4dd5a425Step6()
}
func (__ractx *_ra4dd5a425Ctx) _ra4dd5a425If3() {
	if __ractx._ra4dd5a425Cond4() {
		__ractx._ra4dd5a425Then5()
	}
}
func (__ractx *_ra4dd5a425Ctx) _ra4dd5a425Cond8() bool {
	return !strings.Contains(__ractx.v1.String(), "5 fixtures validated")
}
func (__ractx *_ra4dd5a425Ctx) _ra4dd5a425Step10() {
	__ractx.v0.Fatalf("unexpected output: %s", __ractx.v1.String())
}
func (__ractx *_ra4dd5a425Ctx) _ra4dd5a425Then9() {
	__ractx._ra4dd5a425Step10()
}
func (__ractx *_ra4dd5a425Ctx) _ra4dd5a425If7() {
	if __ractx._ra4dd5a425Cond8() {
		__ractx._ra4dd5a425Then9()
	}
}
func (__ractx *_ra4dd5a425Ctx) _ra4dd5a425Cond12() bool {
	return strings.Contains(__ractx.v1.String(), "Set REASSAY_RUN_CASES")
}
func (__ractx *_ra4dd5a425Ctx) _ra4dd5a425Step14() {
	__ractx.v0.Fatalf("explicit validation suggested integration: %s", __ractx.v1.String())
}
func (__ractx *_ra4dd5a425Ctx) _ra4dd5a425Then13() {
	__ractx._ra4dd5a425Step14()
}
func (__ractx *_ra4dd5a425Ctx) _ra4dd5a425If11() {
	if __ractx._ra4dd5a425Cond12() {
		__ractx._ra4dd5a425Then13()
	}
}
func (__ractx *_ra4dd5a425Ctx) execute() {
	__ractx._ra4dd5a425Step1()
	{
		__ractx.v1 = *new(bytes.Buffer)
	}
	{
		__ractx.v2 = *new(bytes.Buffer)
	}
	__ractx._ra4dd5a425Step2()
	__ractx._ra4dd5a425If3()
	__ractx._ra4dd5a425If7()
	__ractx._ra4dd5a425If11()
}

var _ra4dd5a425Return = &struct{}{}

type _ra4dd5a425Loop struct {
	id        int
	breakLoop bool
}
