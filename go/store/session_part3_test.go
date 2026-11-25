package store

import "testing"

func TestSessionCreateAlwaysFresh(t *testing.T) {
	__ractx := &_ra6e8e29bbCtx{v0: t}
	defer func() {
		value := recover()
		_ra6e8e29bbRecoverReturn(value)
	}()
	defer func() {
		_ra6e8e29bbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra6e8e29bbCtx struct {
	v0     *testing.T
	v1     *Store
	v2     *Session
	v3     error
	v4     *Session
	v5     *Session
	v6     []*Session
	v7     string
	v8     error
	defers []func()
	t10    []*Session
	t11    []string
}

func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbStep1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbStep2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Create(`/work/a`, "deepseek", "flash")
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbCond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbStep6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbThen5() {
	__ractx._ra6e8e29bbStep6()
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbIf3() {
	if __ractx._ra6e8e29bbCond4() {
		__ractx._ra6e8e29bbThen5()
	}
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbStep7() {
	__ractx.v4, __ractx.v3 = __ractx.v1.Create(`/work/a`, "deepseek", "flash")
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbCond9() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbStep11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbThen10() {
	__ractx._ra6e8e29bbStep11()
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbIf8() {
	if __ractx._ra6e8e29bbCond9() {
		__ractx._ra6e8e29bbThen10()
	}
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbCond13() bool {
	return __ractx.v2.ID() == __ractx.v4.ID()
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbStep15() {
	__ractx.v0.Fatalf("the same combination should not reuse a session: %s", __ractx.v2.ID())
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbThen14() {
	__ractx._ra6e8e29bbStep15()
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbIf12() {
	if __ractx._ra6e8e29bbCond13() {
		__ractx._ra6e8e29bbThen14()
	}
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbCond17() bool {
	return __ractx.v2.ID() != "s1" || __ractx.v4.ID() != "s2"
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbStep19() {
	__ractx.v0.Fatalf("ID assignment is wrong: %q %q", __ractx.v2.ID(), __ractx.v4.ID())
}
