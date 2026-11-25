package store

import (
	"strings"
	"testing"
)

func TestQueriesCoverLineageSQL(t *testing.T) {
	joined := strings.Join(Queries(), "\n")
	for _, needle := range []string{"session_meta",
		"insert into session_meta", "coalesce(m.parent", "coalesce(m.root",
		"coalesce(m.depth", "coalesce(m.kind", "where m.parent = ?"} {
		if !strings.Contains(joined, needle) {
			t.Fatalf("Queries() does not contain %q", needle)
		}
	}
}
func TestChildrenAfterKilledChild(t *testing.T) {
	__ractx := &_ra2b695dd5Ctx{v0: t}
	defer func() {
		value := recover()
		_ra2b695dd5RecoverReturn(value)
	}()
	defer func() {
		_ra2b695dd5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2b695dd5Ctx struct {
	v0     *testing.T
	v1     *Store
	v2     *Session
	v3     error
	v4     *Session
	v5     error
	v6     []*Session
	v7     error
	defers []func()
}

func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Step1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Step2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Create(`/work/root`, "deepseek", "flash")
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Then5() {
	__ractx._ra2b695dd5Step6()
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5If3() {
	if __ractx._ra2b695dd5Cond4() {
		__ractx._ra2b695dd5Then5()
	}
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Step7() {
	__ractx.v4, __ractx.v3 = __ractx.v1.CreateChild(`/work/root`, "deepseek", "flash", __ractx.v2.ID(), 1)
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Cond9() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Step11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Then10() {
	__ractx._ra2b695dd5Step11()
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5If8() {
	if __ractx._ra2b695dd5Cond9() {
		__ractx._ra2b695dd5Then10()
	}
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Cond13() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5IfInit14() {
	__ractx.v5 = __ractx.v4.Kill("subtask cancelled")
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Step16() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra2b695dd5Ctx) _ra2b695dd5Then15() {
	__ractx._ra2b695dd5Step16()
}
