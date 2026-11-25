package world

func (o Op) applyLineEdit(w *World) (result1 error) {
	__ractx := &_ra2542259cCtx{v0: o, v1: w}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra2542259cRecoverReturn(value)
	}()
	defer func() {
		_ra2542259cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra2542259cCtx struct {
	v0     Op
	v1     *World
	t2     error
	v3     []byte
	v4     error
	v5     []byte
	v6     Doc
	v7     error
	v8     Doc
	v9     error
	defers []func()
	t11    Kind
}

func (__ractx *_ra2542259cCtx) _ra2542259cStep1() {
	__ractx.v3, __ractx.v4 = __ractx.v1.ReadBytes(__ractx.v0.Path)
}
func (__ractx *_ra2542259cCtx) _ra2542259cCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra2542259cCtx) _ra2542259cThen4() {
	{
		__ractx.t2 = __ractx.v4
		panic(_ra2542259cReturn)
	}
}
func (__ractx *_ra2542259cCtx) _ra2542259cIf2() {
	if __ractx._ra2542259cCond3() {
		__ractx._ra2542259cThen4()
	}
}
func (__ractx *_ra2542259cCtx) _ra2542259cCase6() bool {
	return __ractx.t11 == KindRedirectAppend
}
func (__ractx *_ra2542259cCtx) _ra2542259cStep8() {
	__ractx.v5 = append(__ractx.v3, __ractx.v0.Content...)
}
func (__ractx *_ra2542259cCtx) _ra2542259cCaseBody7() {
	__ractx._ra2542259cStep8()
}
func (__ractx *_ra2542259cCtx) _ra2542259cCase9() bool {
	return __ractx.t11 == KindSedSubst
}
func (__ractx *_ra2542259cCtx) _ra2542259cStep11() {
	__ractx.v5, __ractx.v4 = SpliceLines(__ractx.v3, __ractx.v0.From, __ractx.v0.To, __ractx.v0.Content)
}
func (__ractx *_ra2542259cCtx) _ra2542259cCaseBody10() {
	__ractx._ra2542259cStep11()
}
func (__ractx *_ra2542259cCtx) _ra2542259cCase12() bool {
	return __ractx.t11 == KindSedInsert
}
func (__ractx *_ra2542259cCtx) _ra2542259cStep14() {
	__ractx.v5, __ractx.v4 = InsertLines(__ractx.v3, __ractx.v0.After, __ractx.v0.Content)
}
func (__ractx *_ra2542259cCtx) _ra2542259cCaseBody13() {
	__ractx._ra2542259cStep14()
}
func (__ractx *_ra2542259cCtx) _ra2542259cCase15() bool {
	return __ractx.t11 == KindSedDelete
}
func (__ractx *_ra2542259cCtx) _ra2542259cStep17() {
	__ractx.v6, __ractx.v7 = ParseDoc(__ractx.v3)
}
func (__ractx *_ra2542259cCtx) _ra2542259cCond19() bool {
	return __ractx.v7 != nil
}
