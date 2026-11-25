package world

func restoreAfterDelete(w *World, path string, from, to uint64) (result1 Op, result2 error) {
	__ractx := &_rae62dea42Ctx{v0: w, v1: path, v2: from, v3: to}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		_rae62dea42RecoverReturn(value)
	}()
	defer func() {
		_rae62dea42RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rae62dea42Ctx struct {
	v0     *World
	v1     string
	v2     uint64
	v3     uint64
	t4     Op
	t5     error
	v6     []byte
	v7     error
	v8     Doc
	v9     []byte
	v10    []string
	defers []func()
}

func (__ractx *_rae62dea42Ctx) _rae62dea42Step1() {
	__ractx.v6, __ractx.v7 = __ractx.v0.ReadBytes(__ractx.v1)
}
func (__ractx *_rae62dea42Ctx) _rae62dea42Cond3() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rae62dea42Ctx) _rae62dea42Then4() {
	{
		__ractx.t4, __ractx.t5 = Op{}, __ractx.v7
		panic(_rae62dea42Return)
	}
}
func (__ractx *_rae62dea42Ctx) _rae62dea42If2() {
	if __ractx._rae62dea42Cond3() {
		__ractx._rae62dea42Then4()
	}
}
func (__ractx *_rae62dea42Ctx) _rae62dea42Step5() {
	__ractx.v8, __ractx.v7 = ParseDoc(__ractx.v6)
}
func (__ractx *_rae62dea42Ctx) _rae62dea42Cond7() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rae62dea42Ctx) _rae62dea42Then8() {
	{
		__ractx.t4, __ractx.t5 = Op{}, __ractx.v7
		panic(_rae62dea42Return)
	}
}
func (__ractx *_rae62dea42Ctx) _rae62dea42If6() {
	if __ractx._rae62dea42Cond7() {
		__ractx._rae62dea42Then8()
	}
}
func (__ractx *_rae62dea42Ctx) _rae62dea42Step9() {
	__ractx.v9, __ractx.v7 = __ractx.v8.Range(__ractx.v2, __ractx.v3)
}
func (__ractx *_rae62dea42Ctx) _rae62dea42Cond11() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rae62dea42Ctx) _rae62dea42Then12() {
	{
		__ractx.t4, __ractx.t5 = Op{}, __ractx.v7
		panic(_rae62dea42Return)
	}
}
func (__ractx *_rae62dea42Ctx) _rae62dea42If10() {
	if __ractx._rae62dea42Cond11() {
		__ractx._rae62dea42Then12()
	}
}
func (__ractx *_rae62dea42Ctx) _rae62dea42Step13() {
	__ractx.v10, __ractx.v7 = TextLines(__ractx.v9)
}
func (__ractx *_rae62dea42Ctx) _rae62dea42Cond15() bool {
	return __ractx.v7 != nil
}
