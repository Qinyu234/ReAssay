package world

func restoreAfterEdit(w *World, path string, from, to uint64, content []byte) (result1 Op, result2 error) {
	__ractx := &_ra36ea833fCtx{v0: w, v1: path, v2: from, v3: to, v4: content}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		result2 = __ractx.t6
		_ra36ea833fRecoverReturn(value)
	}()
	defer func() {
		_ra36ea833fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra36ea833fCtx struct {
	v0     *World
	v1     string
	v2     uint64
	v3     uint64
	v4     []byte
	t5     Op
	t6     error
	v7     []byte
	v8     error
	v9     Doc
	v10    []byte
	v11    []string
	v12    []string
	defers []func()
}

func (__ractx *_ra36ea833fCtx) _ra36ea833fStep1() {
	__ractx.v7, __ractx.v8 = __ractx.v0.ReadBytes(__ractx.v1)
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fCond3() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fThen4() {
	{
		__ractx.t5, __ractx.t6 = Op{}, __ractx.v8
		panic(_ra36ea833fReturn)
	}
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fIf2() {
	if __ractx._ra36ea833fCond3() {
		__ractx._ra36ea833fThen4()
	}
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fStep5() {
	__ractx.v9, __ractx.v8 = ParseDoc(__ractx.v7)
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fCond7() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fThen8() {
	{
		__ractx.t5, __ractx.t6 = Op{}, __ractx.v8
		panic(_ra36ea833fReturn)
	}
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fIf6() {
	if __ractx._ra36ea833fCond7() {
		__ractx._ra36ea833fThen8()
	}
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fStep9() {
	__ractx.v10, __ractx.v8 = __ractx.v9.Range(__ractx.v2, __ractx.v3)
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fCond11() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fThen12() {
	{
		__ractx.t5, __ractx.t6 = Op{}, __ractx.v8
		panic(_ra36ea833fReturn)
	}
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fIf10() {
	if __ractx._ra36ea833fCond11() {
		__ractx._ra36ea833fThen12()
	}
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fStep13() {
	__ractx.v11, __ractx.v8 = TextLines(__ractx.v10)
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fCond15() bool {
	return __ractx.v8 != nil
}
