package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func TestReadsLeaveNoRecord(t *testing.T) {
	__ractx := &_ra8067fe41Ctx{v0: t}
	defer func() {
		value := recover()
		_ra8067fe41RecoverReturn(value)
	}()
	defer func() {
		_ra8067fe41RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8067fe41Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     string
	v5     Reply
	v6     []world.Record
	v7     error
	defers []func()
	t9     []string
}

func (__ractx *_ra8067fe41Ctx) _ra8067fe41Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, map[string]string{"a.txt": "hello\n"})
}
func (__ractx *_ra8067fe41Ctx) _ra8067fe41RangeValue3() {
	__ractx.t9 = []string{"cat a.txt", "grep -n hello a.txt", "ls", "go version"}
}
func (__ractx *_ra8067fe41Ctx) _ra8067fe41Step5() {
	__ractx.v5 = __ractx.v1.Run(context.Background(), __ractx.v4, "")
}
func (__ractx *_ra8067fe41Ctx) _ra8067fe41Cond7() bool {
	return __ractx.v5.Err != nil
}
func (__ractx *_ra8067fe41Ctx) _ra8067fe41Step9() {
	__ractx.v0.Fatalf("%q: %v", __ractx.v4, __ractx.v5.Err)
}
func (__ractx *_ra8067fe41Ctx) _ra8067fe41Then8() {
	__ractx._ra8067fe41Step9()
}
func (__ractx *_ra8067fe41Ctx) _ra8067fe41If6() {
	if __ractx._ra8067fe41Cond7() {
		__ractx._ra8067fe41Then8()
	}
}
func (__ractx *_ra8067fe41Ctx) _ra8067fe41Loop4() {
	__ractx._ra8067fe41Step5()
	__ractx._ra8067fe41If6()
}
func (__ractx *_ra8067fe41Ctx) _ra8067fe41Range2() {
	__ractx._ra8067fe41RangeValue3()
	for _, __ractx.v4 = range __ractx.t9 {
		if _ra8067fe41RunLoop(1, func() {
			__ractx._ra8067fe41Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra8067fe41Ctx) _ra8067fe41Step10() {
	__ractx.v6, __ractx.v7 = __ractx.v3.Records()
}
func (__ractx *_ra8067fe41Ctx) _ra8067fe41Cond12() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra8067fe41Ctx) _ra8067fe41Step14() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_ra8067fe41Ctx) _ra8067fe41Then13() {
	__ractx._ra8067fe41Step14()
}
func (__ractx *_ra8067fe41Ctx) _ra8067fe41If11() {
	if __ractx._ra8067fe41Cond12() {
		__ractx._ra8067fe41Then13()
	}
}
func (__ractx *_ra8067fe41Ctx) _ra8067fe41Cond16() bool {
	return len(__ractx.v6) != 0
}
func (__ractx *_ra8067fe41Ctx) _ra8067fe41Step18() {
	__ractx.v0.Fatalf("read-only operations left %d records", len(__ractx.v6))
}
func (__ractx *_ra8067fe41Ctx) _ra8067fe41Then17() {
	__ractx._ra8067fe41Step18()
}
