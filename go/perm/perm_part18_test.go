package perm

import "testing"

func _ra94360514All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra94360514Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestNarrowRemovesDelegate(t *testing.T) {
	__ractx := &_ra488bb6d8Ctx{v0: t}
	defer func() {
		value := recover()
		_ra488bb6d8RecoverReturn(value)
	}()
	defer func() {
		_ra488bb6d8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra488bb6d8Ctx struct {
	v0     *testing.T
	v1     Options
	v2     Capability
	v3     Capability
	v4     error
	v5     error
	v6     Capability
	v7     error
	defers []func()
}

func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Step1() {
	__ractx.v1 = testOptions()
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Step2() {
	__ractx.v1.Delegate = true
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Step3() {
	__ractx.v2 = mustGrant(__ractx.v0, __ractx.v1)
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Step4() {
	__ractx.v3, __ractx.v4 = __ractx.v2.Narrow("sess-child", false)
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Cond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Step8() {
	__ractx.v0.Fatalf("Narrow: %v", __ractx.v4)
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Then7() {
	__ractx._ra488bb6d8Step8()
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8If5() {
	if __ractx._ra488bb6d8Cond6() {
		__ractx._ra488bb6d8Then7()
	}
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Cond10() bool {
	return __ractx.v3.Delegate()
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Step12() {
	__ractx.v0.Fatal("with delegate=false the child capability should not still be able to delegate")
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Then11() {
	__ractx._ra488bb6d8Step12()
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8If9() {
	if __ractx._ra488bb6d8Cond10() {
		__ractx._ra488bb6d8Then11()
	}
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Cond14() bool {
	return kindSet(__ractx.v3.Kinds())[KindDelegate]
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Step16() {
	__ractx.v0.Fatalf("with delegate=false the child capability still contains the delegate kind: %v", __ractx.v3.Kinds())
}
