package world

func (o Op) Apply(w *World) (result1 error) {
	__ractx := &_rafe1c999eCtx{v0: o, v1: w}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rafe1c999eRecoverReturn(value)
	}()
	defer func() {
		_rafe1c999eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rafe1c999eCtx struct {
	v0     Op
	v1     *World
	t2     error
	v3     []byte
	v4     error
	v5     Effect
	v6     error
	defers []func()
	t8     Kind
}

func (__ractx *_rafe1c999eCtx) _rafe1c999eCase2() bool {
	return __ractx.t8 == KindRedirect
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCaseBody3() {
	{
		__ractx.t2 = __ractx.v1.WriteBytes(__ractx.v0.Path, __ractx.v0.Content)
		panic(_rafe1c999eReturn)
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase4() bool {
	return _rafe1c999eAny(func() bool {
		return __ractx.t8 == KindRedirectAppend
	}, func() bool {
		return __ractx.t8 == KindSedSubst
	}, func() bool {
		return __ractx.t8 == KindSedInsert
	}, func() bool {
		return __ractx.t8 == KindSedDelete
	}, func() bool {
		return __ractx.t8 == KindSedRestore
	})
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCaseBody5() {
	{
		__ractx.t2 = __ractx.v0.applyLineEdit(__ractx.v1)
		panic(_rafe1c999eReturn)
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase6() bool {
	return _rafe1c999eAny(func() bool {
		return __ractx.t8 == KindSplice
	}, func() bool {
		return __ractx.t8 == KindSpliceRestore
	})
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCaseBody7() {
	{
		__ractx.t2 = __ractx.v0.applySplice(__ractx.v1)
		panic(_rafe1c999eReturn)
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase8() bool {
	return __ractx.t8 == KindRm
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCaseBody9() {
	{
		__ractx.t2 = __ractx.v1.Hide(__ractx.v0.Path)
		panic(_rafe1c999eReturn)
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase10() bool {
	return __ractx.t8 == KindUnlink
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCaseBody11() {
	{
		__ractx.t2 = __ractx.v1.Remove(__ractx.v0.Path)
		panic(_rafe1c999eReturn)
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase12() bool {
	return __ractx.t8 == KindRmUndo
}
