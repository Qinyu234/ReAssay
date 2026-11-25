package world

func (__ractx *_raa04f51baCtx) _raa04f51baCaseBody11() {
	__ractx._raa04f51baIf12()
	{
		__ractx.t1 = checkpointSamePath(__ractx.v2.Path, __ractx.v0)
		panic(_raa04f51baReturn)
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase15() bool {
	return __ractx.t5 == KindCp
}
func (__ractx *_raa04f51baCtx) _raa04f51baCaseBody16() {
	{
		__ractx.t1 = checkpointRestore(__ractx.v2.Dst, __ractx.v0)
		panic(_raa04f51baReturn)
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase17() bool {
	return __ractx.t5 == KindUnlink
}
func (__ractx *_raa04f51baCtx) _raa04f51baCond20() bool {
	return __ractx.v3.Kind != KindRedirect || __ractx.v3.Content == nil
}
func (__ractx *_raa04f51baCtx) _raa04f51baThen21() {
	{
		__ractx.t1 = unrecoverablePair(__ractx.v0, __ractx.v2.Path)
		panic(_raa04f51baReturn)
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baIf19() {
	if __ractx._raa04f51baCond20() {
		__ractx._raa04f51baThen21()
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCaseBody18() {
	__ractx._raa04f51baIf19()
	{
		__ractx.t1 = checkpointSamePath(__ractx.v2.Path, __ractx.v0)
		panic(_raa04f51baReturn)
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase22() bool {
	return _raa04f51baAny(func() bool {
		return __ractx.t5 == KindSedSubst
	}, func() bool {
		return __ractx.t5 == KindSedInsert
	}, func() bool {
		return __ractx.t5 == KindSedDelete
	}, func() bool {
		return __ractx.t5 == KindSedRestore
	})
}
func (__ractx *_raa04f51baCtx) _raa04f51baCaseBody23() {
	{
		__ractx.t1 = checkpointEdit(__ractx.v0)
		panic(_raa04f51baReturn)
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase24() bool {
	return _raa04f51baAny(func() bool {
		return __ractx.t5 == KindSplice
	}, func() bool {
		return __ractx.t5 == KindSpliceRestore
	})
}
func (__ractx *_raa04f51baCtx) _raa04f51baCaseBody25() {
	{
		__ractx.t1 = checkpointSplice(__ractx.v0)
		panic(_raa04f51baReturn)
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase26() bool {
	return _raa04f51baAny(func() bool {
		return __ractx.t5 == KindRm
	}, func() bool {
		return __ractx.t5 == KindRmUndo
	})
}
func (__ractx *_raa04f51baCtx) _raa04f51baCaseBody27() {
	{
		__ractx.t1 = checkpointRemove(__ractx.v0)
		panic(_raa04f51baReturn)
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase28() bool {
	return __ractx.t5 == KindMv
}
