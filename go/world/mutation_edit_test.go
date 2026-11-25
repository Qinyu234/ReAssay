package world

import "testing"

func TestEditOpsRequireReadablePreImage(t *testing.T) {
	cases := []struct {
		kind Kind
		op   Op
	}{{KindSedSubst, Op{Kind: KindSedSubst, Path: "missing.txt",
		From: 1, To: 1, Content: []byte("x\n")}}, {KindSedInsert,
		Op{Kind: KindSedInsert, Path: "missing.txt", After: 1,
			Content: []byte("x\n")}}, {KindSedDelete, Op{Kind: KindSedDelete,
		Path: "missing.txt", From: 1, To: 1}}, {KindSplice,
		Op{Kind: KindSplice, Path: "missing.txt", Off: 0, Drop: 0, Content: []byte("x")}}}
	for _, tc := range cases {
		t.Run(string(tc.kind), func(t *testing.T) { (&reassayLitadde3f77Capture{v0: tc}).reassayLitadde3f77(t) })
	}
}
func TestSedSubstOutOfRangeIsRejected(t *testing.T) {
	__ractx := &_ra94830dbcCtx{v0: t}
	defer func() {
		value := recover()
		_ra94830dbcRecoverReturn(value)
	}()
	defer func() {
		_ra94830dbcRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra94830dbcCtx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     Op
	v4     error
	v5     string
	v6     error
	defers []func()
}

func (__ractx *_ra94830dbcCtx) _ra94830dbcStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcIfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("a.txt", []byte("only\n"))
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcThen5() {
	__ractx._ra94830dbcStep6()
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcIf2() {
	__ractx._ra94830dbcIfInit4()
	if __ractx._ra94830dbcCond3() {
		__ractx._ra94830dbcThen5()
	}
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcStep7() {
	__ractx.v3 = Op{Kind: KindSedSubst, Path: "a.txt", From: 5, To: 5, Content: []byte("x\n")}
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcCond9() bool {
	return __ractx.v4 == nil
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcIfInit10() {
	__ractx.v4 = __ractx.v3.Apply(__ractx.v1)
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcStep12() {
	__ractx.v0.Fatal("sed_subst with an out-of-range line number returned nil, want an error")
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcThen11() {
	__ractx._ra94830dbcStep12()
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcIf8() {
	__ractx._ra94830dbcIfInit10()
	if __ractx._ra94830dbcCond9() {
		__ractx._ra94830dbcThen11()
	}
}
