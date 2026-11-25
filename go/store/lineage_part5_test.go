package store

import "testing"

type _rabbfe11bbCtx struct {
	v0     *testing.T
	v1     *Store
	v2     *Session
	v3     error
	v4     *Session
	v5     *Session
	v6     string
	v7     string
	v8     int
	v9     string
	v10    string
	v11    string
	v12    int
	v13    string
	v14    *Session
	v15    *Session
	v16    error
	v17    []*Session
	v18    map[string]Header
	v19    *Session
	defers []func()
	t21    []*Session
	t22    []*Session
}

func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Create(`/work/root`, "deepseek", "flash")
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbCond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbThen5() {
	__ractx._rabbfe11bbStep6()
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbIf3() {
	if __ractx._rabbfe11bbCond4() {
		__ractx._rabbfe11bbThen5()
	}
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep7() {
	__ractx.v4, __ractx.v3 = __ractx.v1.CreateChild(`/work/root`, "deepseek", "flash", __ractx.v2.ID(), 1)
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbCond9() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbThen10() {
	__ractx._rabbfe11bbStep11()
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbIf8() {
	if __ractx._rabbfe11bbCond9() {
		__ractx._rabbfe11bbThen10()
	}
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep12() {
	__ractx.v5, __ractx.v3 = __ractx.v1.CreateChild(`/work/root`, "deepseek", "flash", __ractx.v4.ID(), 2)
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbCond14() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep16() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbThen15() {
	__ractx._rabbfe11bbStep16()
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbIf13() {
	if __ractx._rabbfe11bbCond14() {
		__ractx._rabbfe11bbThen15()
	}
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep17() {
	assertLineage(assertLineageArgs{t: __ractx.v0,
		header: __ractx.v4.Header, parent: __ractx.v2.ID(), root: __ractx.v2.ID(), depth: 1, kind: "subagent"})
	assertLineage(assertLineageArgs{t: __ractx.v0,
		header: __ractx.v5.Header, parent: __ractx.v4.ID(), root: __ractx.v2.ID(), depth: 2, kind: "subagent"})
}
