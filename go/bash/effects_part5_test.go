package bash

import (
	"context"
	"reassay/world"
	"testing"
)

func TestGitStatusRecordsNoEffect(t *testing.T) {
	__ractx := &_ra17672717Ctx{v0: t}
	defer func() {
		value := recover()
		_ra17672717RecoverReturn(value)
	}()
	defer func() {
		_ra17672717RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra17672717Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     int
	v4     []world.Pair
	defers []func()
}

func (__ractx *_ra17672717Ctx) _ra17672717Step1() {
	requireGit(__ractx.v0)
}
func (__ractx *_ra17672717Ctx) _ra17672717Step2() {
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_ra17672717Ctx) _ra17672717Cond4() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra17672717Ctx) _ra17672717Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra17672717Ctx) _ra17672717Then5() {
	__ractx._ra17672717Step6()
}
func (__ractx *_ra17672717Ctx) _ra17672717If3() {
	if __ractx._ra17672717Cond4() {
		__ractx._ra17672717Then5()
	}
}
func (__ractx *_ra17672717Ctx) _ra17672717Step7() {
	initRepo(__ractx.v0, __ractx.v1)
	_, __ractx.v3, __ractx.v4, __ractx.v2 = runExternal(context.Background(),
		__ractx.v1, "", testMount(), []string{"git", "status", "--porcelain"}, nil)
}
func (__ractx *_ra17672717Ctx) _ra17672717Cond9() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra17672717Ctx) _ra17672717Step11() {
	__ractx.v0.Fatalf("git status failed: %v", __ractx.v2)
}
func (__ractx *_ra17672717Ctx) _ra17672717Then10() {
	__ractx._ra17672717Step11()
}
func (__ractx *_ra17672717Ctx) _ra17672717If8() {
	if __ractx._ra17672717Cond9() {
		__ractx._ra17672717Then10()
	}
}
func (__ractx *_ra17672717Ctx) _ra17672717Cond13() bool {
	return __ractx.v3 != 0
}
func (__ractx *_ra17672717Ctx) _ra17672717Step15() {
	__ractx.v0.Fatalf("git status exit = %d", __ractx.v3)
}
func (__ractx *_ra17672717Ctx) _ra17672717Then14() {
	__ractx._ra17672717Step15()
}
func (__ractx *_ra17672717Ctx) _ra17672717If12() {
	if __ractx._ra17672717Cond13() {
		__ractx._ra17672717Then14()
	}
}
func (__ractx *_ra17672717Ctx) _ra17672717Cond17() bool {
	return len(__ractx.v4) != 0
}
func (__ractx *_ra17672717Ctx) _ra17672717Step19() {
	__ractx.v0.Fatalf("a read-only command produced %d instruction pairs: %+v", len(__ractx.v4), __ractx.v4)
}
func (__ractx *_ra17672717Ctx) _ra17672717Then18() {
	__ractx._ra17672717Step19()
}
