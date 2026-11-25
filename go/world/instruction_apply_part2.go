package world

func (__ractx *_rafe1c999eCtx) _rafe1c999eCaseBody13() {
	{
		__ractx.t2 = __ractx.v0.applyRmUndo(__ractx.v1)
		panic(_rafe1c999eReturn)
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase14() bool {
	return __ractx.t8 == KindCp
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eStep16() {
	__ractx.v3, __ractx.v4 = __ractx.v1.ReadBytes(__ractx.v0.Src)
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCond18() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eThen19() {
	{
		__ractx.t2 = __ractx.v4
		panic(_rafe1c999eReturn)
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eIf17() {
	if __ractx._rafe1c999eCond18() {
		__ractx._rafe1c999eThen19()
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCaseBody15() {
	__ractx._rafe1c999eStep16()
	__ractx._rafe1c999eIf17()
	{
		__ractx.t2 = __ractx.v1.WriteBytes(__ractx.v0.Dst, __ractx.v3)
		panic(_rafe1c999eReturn)
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase20() bool {
	return __ractx.t8 == KindMv
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCaseBody21() {
	{
		__ractx.t2 = __ractx.v1.Rename(__ractx.v0.Src, __ractx.v0.Dst)
		panic(_rafe1c999eReturn)
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase22() bool {
	return __ractx.t8 == KindMkdir
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCaseBody23() {
	{
		__ractx.t2 = __ractx.v1.CreateDir(__ractx.v0.Path)
		panic(_rafe1c999eReturn)
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase24() bool {
	return __ractx.t8 == KindRmdir
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCaseBody25() {
	{
		__ractx.t2 = __ractx.v1.RemoveDir(__ractx.v0.Path)
		panic(_rafe1c999eReturn)
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase26() bool {
	return __ractx.t8 == KindExtEffect
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCaseBody27() {
	{
		__ractx.t2 = nil
		panic(_rafe1c999eReturn)
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase28() bool {
	return __ractx.t8 == KindExtEffectUndo
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eStep30() {
	__ractx.v5, __ractx.v6 = ParseEffect(__ractx.v0)
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCond32() bool {
	return __ractx.v6 != nil
}
