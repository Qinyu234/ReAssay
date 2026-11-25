package world

func (o Op) applyRmUndo(w *World) (result1 error) {
	__ractx := &_rab4923fa8Ctx{v0: o, v1: w}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rab4923fa8RecoverReturn(value)
	}()
	defer func() {
		_rab4923fa8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab4923fa8Ctx struct {
	v0     Op
	v1     *World
	t2     error
	v3     []byte
	v4     error
	v5     error
	v6     []byte
	v7     bool
	v8     error
	v9     error
	defers []func()
}

func (__ractx *_rab4923fa8Ctx) _rab4923fa8Cond2() bool {
	return len(__ractx.v0.Pre) == 0
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8Then3() {
	{
		__ractx.t2 = ErrUnverifiedRmUndo
		panic(_rab4923fa8Return)
	}
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8If1() {
	if __ractx._rab4923fa8Cond2() {
		__ractx._rab4923fa8Then3()
	}
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8Cond5() bool {
	return __ractx.v1.IsHidden(__ractx.v0.Path)
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8Step7() {
	__ractx.v3, __ractx.v4 = readHiddenBytes(__ractx.v1, __ractx.v0.Path)
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8Cond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8Then10() {
	{
		__ractx.t2 = __ractx.v4
		panic(_rab4923fa8Return)
	}
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8If8() {
	if __ractx._rab4923fa8Cond9() {
		__ractx._rab4923fa8Then10()
	}
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8Cond12() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8IfInit13() {
	__ractx.v5 = verifyPreImage(__ractx.v3, __ractx.v0)
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8Then14() {
	{
		__ractx.t2 = __ractx.v5
		panic(_rab4923fa8Return)
	}
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8If11() {
	__ractx._rab4923fa8IfInit13()
	if __ractx._rab4923fa8Cond12() {
		__ractx._rab4923fa8Then14()
	}
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8Then6() {
	__ractx._rab4923fa8Step7()
	__ractx._rab4923fa8If8()
	__ractx._rab4923fa8If11()
	{
		__ractx.t2 = __ractx.v1.Unhide(__ractx.v0.Path)
		panic(_rab4923fa8Return)
	}
}
