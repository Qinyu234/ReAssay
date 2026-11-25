package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func TestEditReplacesUniqueTextAndUndoRestores(t *testing.T) {
	__ractx := &_ra3ecb7a25Ctx{v0: t}
	defer func() {
		value := recover()
		_ra3ecb7a25RecoverReturn(value)
	}()
	defer func() {
		_ra3ecb7a25RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra3ecb7a25Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     Reply
	v5     string
	v6     error
	v7     string
	defers []func()
}

func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, map[string]string{"a.txt": "one two one"})
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25Step2() {
	__ractx.v4 = __ractx.v1.Edit(context.Background(), "a.txt", "two", "TWO", "")
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25Cond4() bool {
	return __ractx.v4.Err != nil
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25Step6() {
	__ractx.v0.Fatalf("edit: %v", __ractx.v4.Err)
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25Then5() {
	__ractx._ra3ecb7a25Step6()
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25If3() {
	if __ractx._ra3ecb7a25Cond4() {
		__ractx._ra3ecb7a25Then5()
	}
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25Cond8() bool {
	return __ractx.v4.Output != "edited a.txt"
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25Step10() {
	__ractx.v0.Fatalf("output = %q", __ractx.v4.Output)
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25Then9() {
	__ractx._ra3ecb7a25Step10()
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25If7() {
	if __ractx._ra3ecb7a25Cond8() {
		__ractx._ra3ecb7a25Then9()
	}
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25Cond12() bool {
	return __ractx.v5 != "one TWO one"
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25IfInit13() {
	__ractx.v5, _ = __ractx.v2.Read("a.txt")
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25Step15() {
	__ractx.v0.Fatalf("content = %q", __ractx.v5)
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25Then14() {
	__ractx._ra3ecb7a25Step15()
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25If11() {
	__ractx._ra3ecb7a25IfInit13()
	if __ractx._ra3ecb7a25Cond12() {
		__ractx._ra3ecb7a25Then14()
	}
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25Cond17() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25IfInit18() {
	_, __ractx.v6 = __ractx.v3.Undo(__ractx.v2)
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25Step20() {
	__ractx.v0.Fatalf("undo: %v", __ractx.v6)
}
