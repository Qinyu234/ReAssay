package world

import "testing"

func TestUndoGroupAtTail(t *testing.T) {
	__ractx := &_ra85a67d87Ctx{v0: t}
	defer func() {
		value := recover()
		_ra85a67d87RecoverReturn(value)
	}()
	defer func() {
		_ra85a67d87RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra85a67d87Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     int
	v5     bool
	v6     bool
	v7     string
	v8     bool
	v9     bool
	defers []func()
	t11    []string
}

func (__ractx *_ra85a67d87Ctx) _ra85a67d87Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Then4() {
	__ractx._ra85a67d87Step5()
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87If2() {
	if __ractx._ra85a67d87Cond3() {
		__ractx._ra85a67d87Then4()
	}
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Step6() {
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "a.txt", "a", "g1")
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "b.txt", "b", "g1")
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "c.txt", "c", "g2")
	__ractx.v4, __ractx.v3 = __ractx.v2.UndoGroup(__ractx.v1, "g2")
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Step10() {
	__ractx.v0.Fatalf("UndoGroup g2: %v", __ractx.v3)
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Then9() {
	__ractx._ra85a67d87Step10()
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87If7() {
	if __ractx._ra85a67d87Cond8() {
		__ractx._ra85a67d87Then9()
	}
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Cond12() bool {
	return __ractx.v4 != 1
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Step14() {
	__ractx.v0.Fatalf("undo g2 count = %d", __ractx.v4)
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Then13() {
	__ractx._ra85a67d87Step14()
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87If11() {
	if __ractx._ra85a67d87Cond12() {
		__ractx._ra85a67d87Then13()
	}
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Cond16() bool {
	return __ractx.v5
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87IfInit17() {
	__ractx.v5, _ = __ractx.v1.ExistsFile("c.txt")
}
