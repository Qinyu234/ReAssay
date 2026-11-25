package codemode

import "testing"

func TestCompileBindsPrincipalAndProvenance(t *testing.T) {
	__ractx := &_ra138900fCtx{v0: t}
	defer func() {
		value := recover()
		_ra138900fRecoverReturn(value)
	}()
	defer func() {
		_ra138900fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra138900fCtx struct {
	v0     *testing.T
	v1     *Program
	v2     error
	v3     []Stage
	v4     Stage
	defers []func()
	t6     []Stage
}

func (__ractx *_ra138900fCtx) _ra138900fStep1() {
	__ractx.v1, __ractx.v2 = Compile("user-42", "echo hi > a.txt && cat a.txt")
}
func (__ractx *_ra138900fCtx) _ra138900fCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra138900fCtx) _ra138900fStep5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra138900fCtx) _ra138900fThen4() {
	__ractx._ra138900fStep5()
}
func (__ractx *_ra138900fCtx) _ra138900fIf2() {
	if __ractx._ra138900fCond3() {
		__ractx._ra138900fThen4()
	}
}
func (__ractx *_ra138900fCtx) _ra138900fCond7() bool {
	return __ractx.v1.UserID() != "user-42"
}
func (__ractx *_ra138900fCtx) _ra138900fStep9() {
	__ractx.v0.Fatalf("user_id = %q", __ractx.v1.UserID())
}
func (__ractx *_ra138900fCtx) _ra138900fThen8() {
	__ractx._ra138900fStep9()
}
func (__ractx *_ra138900fCtx) _ra138900fIf6() {
	if __ractx._ra138900fCond7() {
		__ractx._ra138900fThen8()
	}
}
func (__ractx *_ra138900fCtx) _ra138900fStep10() {
	__ractx.v3 = __ractx.v1.Stages()
}
func (__ractx *_ra138900fCtx) _ra138900fCond12() bool {
	return len(__ractx.v3) != 2
}
func (__ractx *_ra138900fCtx) _ra138900fStep14() {
	__ractx.v0.Fatalf("stages = %d", len(__ractx.v3))
}
func (__ractx *_ra138900fCtx) _ra138900fThen13() {
	__ractx._ra138900fStep14()
}
func (__ractx *_ra138900fCtx) _ra138900fIf11() {
	if __ractx._ra138900fCond12() {
		__ractx._ra138900fThen13()
	}
}
func (__ractx *_ra138900fCtx) _ra138900fCond16() bool {
	return __ractx.v3[1].Operator != "&&" || !__ractx.v3[0].Writes
}
func (__ractx *_ra138900fCtx) _ra138900fStep18() {
	__ractx.v0.Fatalf("compiled stages = %+v", __ractx.v3)
}
func (__ractx *_ra138900fCtx) _ra138900fThen17() {
	__ractx._ra138900fStep18()
}
func (__ractx *_ra138900fCtx) _ra138900fIf15() {
	if __ractx._ra138900fCond16() {
		__ractx._ra138900fThen17()
	}
}
