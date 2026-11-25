package bash

import (
	"context"
	"reassay/world"
	"strings"
	"testing"
)

func testMount() Mount {
	return Mount{Owner: "alice", Project: "proj"}
}
func runNamespace(t *testing.T, w *world.World, mount Mount,
	cwd, script string) (result1 string, result2 string, result3 int, result4 error) {
	__ractx := &_ra969dc567Ctx{v0: t, v1: w, v2: mount, v3: cwd, v4: script}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		result2 = __ractx.t6
		result3 = __ractx.t7
		result4 = __ractx.t8
		_ra969dc567RecoverReturn(value)
	}()
	defer func() {
		_ra969dc567RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra969dc567Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     Mount
	v3     string
	v4     string
	t5     string
	t6     string
	t7     int
	t8     error
	v9     *Script
	v10    error
	v11    strings.Builder
	v12    int
	v13    Atom
	v14    string
	v15    int
	v16    string
	v17    error
	defers []func()
	t19    []Atom
}

func (__ractx *_ra969dc567Ctx) _ra969dc567Step1() {
	__ractx.v0.Helper()
	__ractx.v9, __ractx.v10 = ParseScript(__ractx.v4)
}
func (__ractx *_ra969dc567Ctx) _ra969dc567Cond3() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra969dc567Ctx) _ra969dc567Step5() {
	__ractx.v0.Fatalf("ParseScript(%q): %v", __ractx.v4, __ractx.v10)
}
func (__ractx *_ra969dc567Ctx) _ra969dc567Then4() {
	__ractx._ra969dc567Step5()
}
func (__ractx *_ra969dc567Ctx) _ra969dc567If2() {
	if __ractx._ra969dc567Cond3() {
		__ractx._ra969dc567Then4()
	}
}
func (__ractx *_ra969dc567Ctx) _ra969dc567Step6() {
	__ractx.v12 = 0
}
func (__ractx *_ra969dc567Ctx) _ra969dc567RangeValue8() {
	__ractx.t19 = __ractx.v9.Atoms
}
func (__ractx *_ra969dc567Ctx) _ra969dc567Step10() {
	__ractx.v14, __ractx.v15, _, __ractx.v16,
		__ractx.v17 = Run(context.Background(), __ractx.v1, __ractx.v13, __ractx.v3, __ractx.v2)
	__ractx.v11.WriteString(__ractx.v14)
	__ractx.v3 = __ractx.v16
	__ractx.v12 = __ractx.v15
}
func (__ractx *_ra969dc567Ctx) _ra969dc567Cond12() bool {
	return __ractx.v17 != nil
}
func (__ractx *_ra969dc567Ctx) _ra969dc567Then13() {
	{
		__ractx.t5, __ractx.t6, __ractx.t7, __ractx.t8 = __ractx.v11.String(), __ractx.v3, __ractx.v12, __ractx.v17
		panic(_ra969dc567Return)
	}
}
func (__ractx *_ra969dc567Ctx) _ra969dc567If11() {
	if __ractx._ra969dc567Cond12() {
		__ractx._ra969dc567Then13()
	}
}
func (__ractx *_ra969dc567Ctx) _ra969dc567Loop9() {
	__ractx._ra969dc567Step10()
	__ractx._ra969dc567If11()
}
