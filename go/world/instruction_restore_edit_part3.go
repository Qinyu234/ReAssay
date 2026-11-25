package world

func _ra36ea833fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra36ea833fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func restoreAfterInsert(w *World, path string, after uint64, content []byte) (result1 Op, result2 error) {
	__ractx := &_rae544119cCtx{v0: w, v1: path, v2: after, v3: content}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		_rae544119cRecoverReturn(value)
	}()
	defer func() {
		_rae544119cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rae544119cCtx struct {
	v0     *World
	v1     string
	v2     uint64
	v3     []byte
	t4     Op
	t5     error
	v6     []byte
	v7     error
	v8     error
	v9     []string
	defers []func()
}

func (__ractx *_rae544119cCtx) _rae544119cStep1() {
	__ractx.v6, __ractx.v7 = __ractx.v0.ReadBytes(__ractx.v1)
}
func (__ractx *_rae544119cCtx) _rae544119cCond3() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rae544119cCtx) _rae544119cThen4() {
	{
		__ractx.t4, __ractx.t5 = Op{}, __ractx.v7
		panic(_rae544119cReturn)
	}
}
func (__ractx *_rae544119cCtx) _rae544119cIf2() {
	if __ractx._rae544119cCond3() {
		__ractx._rae544119cThen4()
	}
}
func (__ractx *_rae544119cCtx) _rae544119cCond6() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rae544119cCtx) _rae544119cIfInit7() {
	_, __ractx.v8 = ParseDoc(__ractx.v6)
}
func (__ractx *_rae544119cCtx) _rae544119cThen8() {
	{
		__ractx.t4, __ractx.t5 = Op{}, __ractx.v8
		panic(_rae544119cReturn)
	}
}
func (__ractx *_rae544119cCtx) _rae544119cIf5() {
	__ractx._rae544119cIfInit7()
	if __ractx._rae544119cCond6() {
		__ractx._rae544119cThen8()
	}
}
func (__ractx *_rae544119cCtx) _rae544119cStep9() {
	__ractx.v9, __ractx.v7 = TextLines(__ractx.v3)
}
func (__ractx *_rae544119cCtx) _rae544119cCond11() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rae544119cCtx) _rae544119cThen12() {
	{
		__ractx.t4, __ractx.t5 = Op{}, __ractx.v7
		panic(_rae544119cReturn)
	}
}
