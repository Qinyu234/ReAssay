package bash

import (
	"reassay/world"
	"testing"
)

func _rac98188eaAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac98188eaAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestBelowMountUsesTheWorld(t *testing.T) {
	__ractx := &_ra8cb62600Ctx{v0: t}
	defer func() {
		value := recover()
		_ra8cb62600RecoverReturn(value)
	}()
	defer func() {
		_ra8cb62600RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8cb62600Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     Mount
	v3     string
	v4     string
	v5     error
	v6     string
	v7     error
	defers []func()
}

func (__ractx *_ra8cb62600Ctx) _ra8cb62600Step1() {
	__ractx.v1 = newNamespaceWorld(__ractx.v0, map[string]string{"d/a.txt": "one\n"})
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600Step2() {
	__ractx.v2 = testMount()
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600Step3() {
	__ractx.v3, __ractx.v4, _, __ractx.v5 = runNamespace(__ractx.v0,
		__ractx.v1, __ractx.v2, __ractx.v2.Path(), "cd d ; cat a.txt ; echo two > b.txt ; pwd")
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600Cond5() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600Step7() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600Then6() {
	__ractx._ra8cb62600Step7()
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600If4() {
	if __ractx._ra8cb62600Cond5() {
		__ractx._ra8cb62600Then6()
	}
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600Cond9() bool {
	return __ractx.v4 != __ractx.v2.Virtual("d")
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600Step11() {
	__ractx.v0.Fatalf("cwd = %q, want %q", __ractx.v4, __ractx.v2.Virtual("d"))
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600Then10() {
	__ractx._ra8cb62600Step11()
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600If8() {
	if __ractx._ra8cb62600Cond9() {
		__ractx._ra8cb62600Then10()
	}
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600Cond13() bool {
	return __ractx.v3 != "one\n/alice/proj/d\n"
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600Step15() {
	__ractx.v0.Fatalf("output = %q", __ractx.v3)
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600Then14() {
	__ractx._ra8cb62600Step15()
}
