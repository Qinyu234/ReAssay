package store

import "testing"

func insertSession(t *testing.T, st *Store, id, provider, model string) {
	t.Helper()
	if _, err := st.db.Exec(st.q(sqlInsertSession), id, provider, model, "p", "/w", 1, 1); err != nil {
		t.Fatalf("insert %q: %v", id, err)
	}
}
func TestIDComparisonIsCaseSensitive(t *testing.T) {
	__ractx := &_ra8a66c124Ctx{v0: t}
	defer func() {
		value := recover()
		_ra8a66c124RecoverReturn(value)
	}()
	defer func() {
		_ra8a66c124RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8a66c124Ctx struct {
	v0     *testing.T
	v1     *Store
	v2     *Session
	v3     error
	v4     *Session
	defers []func()
}

func (__ractx *_ra8a66c124Ctx) _ra8a66c124Step1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_ra8a66c124Ctx) _ra8a66c124Step2() {
	insertSession(__ractx.v0, __ractx.v1, "S1", "deepseek", "a")
	insertSession(__ractx.v0, __ractx.v1, "s1", "deepseek", "b")
	__ractx.v2, __ractx.v3 = __ractx.v1.Load("S1")
}
func (__ractx *_ra8a66c124Ctx) _ra8a66c124Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra8a66c124Ctx) _ra8a66c124Step6() {
	__ractx.v0.Fatalf("S1 is gone: %v", __ractx.v3)
}
func (__ractx *_ra8a66c124Ctx) _ra8a66c124Then5() {
	__ractx._ra8a66c124Step6()
}
func (__ractx *_ra8a66c124Ctx) _ra8a66c124If3() {
	if __ractx._ra8a66c124Cond4() {
		__ractx._ra8a66c124Then5()
	}
}
func (__ractx *_ra8a66c124Ctx) _ra8a66c124Step7() {
	__ractx.v4, __ractx.v3 = __ractx.v1.Load("s1")
}
func (__ractx *_ra8a66c124Ctx) _ra8a66c124Cond9() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra8a66c124Ctx) _ra8a66c124Step11() {
	__ractx.v0.Fatalf("s1 is gone: %v", __ractx.v3)
}
func (__ractx *_ra8a66c124Ctx) _ra8a66c124Then10() {
	__ractx._ra8a66c124Step11()
}
func (__ractx *_ra8a66c124Ctx) _ra8a66c124If8() {
	if __ractx._ra8a66c124Cond9() {
		__ractx._ra8a66c124Then10()
	}
}
func (__ractx *_ra8a66c124Ctx) _ra8a66c124Cond13() bool {
	return __ractx.v2.Header.Model == __ractx.v4.Header.Model
}
func (__ractx *_ra8a66c124Ctx) _ra8a66c124Step15() {
	__ractx.v0.Fatalf("S1 and s1 were treated as the same row: model=%s", __ractx.v2.Header.Model)
}
func (__ractx *_ra8a66c124Ctx) _ra8a66c124Then14() {
	__ractx._ra8a66c124Step15()
}
func (__ractx *_ra8a66c124Ctx) _ra8a66c124If12() {
	if __ractx._ra8a66c124Cond13() {
		__ractx._ra8a66c124Then14()
	}
}
