package world

func (o Op) inverseLineEdit(w *World) (result1 Op, result2 error) {
	__ractx := &_raf36f5b1bCtx{v0: o, v1: w}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_raf36f5b1bRecoverReturn(value)
	}()
	defer func() {
		_raf36f5b1bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf36f5b1bCtx struct {
	v0     Op
	v1     *World
	t2     Op
	t3     error
	defers []func()
	t5     Kind
}

func (__ractx *_raf36f5b1bCtx) _raf36f5b1bCase2() bool {
	return __ractx.t5 == KindSedSubst
}
func (__ractx *_raf36f5b1bCtx) _raf36f5b1bCaseBody3() {
	{
		__ractx.t2, __ractx.t3 = restoreAfterEdit(__ractx.v1,
			__ractx.v0.Path, __ractx.v0.From, __ractx.v0.To, __ractx.v0.Content)
		panic(_raf36f5b1bReturn)
	}
}
func (__ractx *_raf36f5b1bCtx) _raf36f5b1bCase4() bool {
	return __ractx.t5 == KindSedInsert
}
func (__ractx *_raf36f5b1bCtx) _raf36f5b1bCaseBody5() {
	{
		__ractx.t2, __ractx.t3 = restoreAfterInsert(__ractx.v1, __ractx.v0.Path, __ractx.v0.After, __ractx.v0.Content)
		panic(_raf36f5b1bReturn)
	}
}
func (__ractx *_raf36f5b1bCtx) _raf36f5b1bCase6() bool {
	return __ractx.t5 == KindSedDelete
}
func (__ractx *_raf36f5b1bCtx) _raf36f5b1bCaseBody7() {
	{
		__ractx.t2, __ractx.t3 = restoreAfterDelete(__ractx.v1, __ractx.v0.Path, __ractx.v0.From, __ractx.v0.To)
		panic(_raf36f5b1bReturn)
	}
}
func (__ractx *_raf36f5b1bCtx) _raf36f5b1bCase8() bool {
	return __ractx.t5 == KindSedRestore
}
func (__ractx *_raf36f5b1bCtx) _raf36f5b1bCaseBody9() {
	{
		__ractx.t2, __ractx.t3 = restoreOfRestore(__ractx.v1, __ractx.v0)
		panic(_raf36f5b1bReturn)
	}
}
func (__ractx *_raf36f5b1bCtx) _raf36f5b1bSwitchDefault10() {
	{
		__ractx.t2, __ractx.t3 = Op{}, nil
		panic(_raf36f5b1bReturn)
	}
}
func (__ractx *_raf36f5b1bCtx) _raf36f5b1bCase11() {
	if __ractx._raf36f5b1bCase8() {
		__ractx._raf36f5b1bCaseBody9()
		return
	} else {
		__ractx._raf36f5b1bSwitchDefault10()
	}
}
func (__ractx *_raf36f5b1bCtx) _raf36f5b1bCase12() {
	if __ractx._raf36f5b1bCase6() {
		__ractx._raf36f5b1bCaseBody7()
		return
	} else {
		__ractx._raf36f5b1bCase11()
	}
}
func (__ractx *_raf36f5b1bCtx) _raf36f5b1bCase13() {
	if __ractx._raf36f5b1bCase4() {
		__ractx._raf36f5b1bCaseBody5()
		return
	} else {
		__ractx._raf36f5b1bCase12()
	}
}
