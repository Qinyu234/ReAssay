package filesystem

import (
	"reassay/world"
	"testing"
)

type _ra3dedb313Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     string
	v5     bool
	v6     error
	v7     []world.Record
	v8     error
	defers []func()
	t10    []string
}

func (__ractx *_ra3dedb313Ctx) _ra3dedb313Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, nil)
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313Step2() {
	runScript(__ractx.v0, __ractx.v1, "mkdir -p a/b/c")
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313RangeValue4() {
	__ractx.t10 = []string{"a", "a/b", "a/b/c"}
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313Step6() {
	__ractx.v5, __ractx.v6 = __ractx.v2.IsDir(__ractx.v4)
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313Cond8() bool {
	return __ractx.v6 != nil || !__ractx.v5
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313Step10() {
	__ractx.v0.Fatalf("%s is not a directory: %v %v", __ractx.v4, __ractx.v5, __ractx.v6)
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313Then9() {
	__ractx._ra3dedb313Step10()
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313If7() {
	if __ractx._ra3dedb313Cond8() {
		__ractx._ra3dedb313Then9()
	}
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313Loop5() {
	__ractx._ra3dedb313Step6()
	__ractx._ra3dedb313If7()
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313Range3() {
	__ractx._ra3dedb313RangeValue4()
	for _, __ractx.v4 = range __ractx.t10 {
		if _ra3dedb313RunLoop(1, func() {
			__ractx._ra3dedb313Loop5()
		}) {
			return
		}
	}
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313Step11() {
	__ractx.v7, __ractx.v8 = __ractx.v3.Records()
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313Cond13() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313Step15() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313Then14() {
	__ractx._ra3dedb313Step15()
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313If12() {
	if __ractx._ra3dedb313Cond13() {
		__ractx._ra3dedb313Then14()
	}
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313Cond17() bool {
	return len(__ractx.v7) != 1 || len(__ractx.v7[0].Pairs) != 3
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313Step19() {
	__ractx.v0.Fatalf("mkdir -p recorded %d rows / %d pairs", len(__ractx.v7), len(__ractx.v7[0].Pairs))
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313Then18() {
	__ractx._ra3dedb313Step19()
}
func (__ractx *_ra3dedb313Ctx) _ra3dedb313If16() {
	if __ractx._ra3dedb313Cond17() {
		__ractx._ra3dedb313Then18()
	}
}
