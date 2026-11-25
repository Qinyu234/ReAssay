package world

func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case15() bool {
	return _ra9fb6c476Any(func() bool {
		return __ractx.t8 == KindSedSubst
	}, func() bool {
		return __ractx.t8 == KindSedInsert
	}, func() bool {
		return __ractx.t8 == KindSedDelete
	}, func() bool {
		return __ractx.t8 == KindSedRestore
	})
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476CaseBody16() {
	{
		__ractx.t2, __ractx.t3 = __ractx.v0.inverseLineEdit(__ractx.v1)
		panic(_ra9fb6c476Return)
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case17() bool {
	return _ra9fb6c476Any(func() bool {
		return __ractx.t8 == KindSplice
	}, func() bool {
		return __ractx.t8 == KindSpliceRestore
	})
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476CaseBody18() {
	{
		__ractx.t2, __ractx.t3 = __ractx.v0.inverseSpliceEdit(__ractx.v1)
		panic(_ra9fb6c476Return)
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case19() bool {
	return _ra9fb6c476Any(func() bool {
		return __ractx.t8 == KindRm
	}, func() bool {
		return __ractx.t8 == KindRmUndo
	})
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476CaseBody20() {
	{
		__ractx.t2, __ractx.t3 = __ractx.v0.inverseRemove(__ractx.v1)
		panic(_ra9fb6c476Return)
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case21() bool {
	return __ractx.t8 == KindUnlink
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476CaseBody22() {
	{
		__ractx.t2, __ractx.t3 = priorOrDelete(__ractx.v1, __ractx.v0.Path)
		panic(_ra9fb6c476Return)
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case23() bool {
	return __ractx.t8 == KindMv
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476CaseBody24() {
	{
		__ractx.t2, __ractx.t3 = Op{Kind: KindMv, Src: __ractx.v0.Dst, Dst: __ractx.v0.Src}, nil
		panic(_ra9fb6c476Return)
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case25() bool {
	return __ractx.t8 == KindMkdir
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476CaseBody26() {
	{
		__ractx.t2, __ractx.t3 = Op{Kind: KindRmdir, Path: __ractx.v0.Path}, nil
		panic(_ra9fb6c476Return)
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case27() bool {
	return __ractx.t8 == KindRmdir
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476CaseBody28() {
	{
		__ractx.t2, __ractx.t3 = Op{Kind: KindMkdir, Path: __ractx.v0.Path}, nil
		panic(_ra9fb6c476Return)
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case29() bool {
	return __ractx.t8 == KindExtEffect
}
