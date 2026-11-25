package bash

func (__ractx *_ra8700a831Ctx) _ra8700a831Step19() {
	__ractx.v8 = "/" + __ractx.v7
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Cond21() bool {
	return __ractx.v6 != "/"
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Step23() {
	__ractx.v8 = __ractx.v6 + "/" + __ractx.v7
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Then22() {
	__ractx._ra8700a831Step23()
}
func (__ractx *_ra8700a831Ctx) _ra8700a831If20() {
	if __ractx._ra8700a831Cond21() {
		__ractx._ra8700a831Then22()
	}
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Step24() {
	__ractx.v9, __ractx.v10, __ractx.v11 = __ractx.v1.Locate(__ractx.v8)
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Cond26() bool {
	return !__ractx.v11
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Then27() {
	{
		__ractx.t4, __ractx.t5 = __ractx.v3, cdNoSuch(__ractx.v2)
		panic(_ra8700a831Return)
	}
}
func (__ractx *_ra8700a831Ctx) _ra8700a831If25() {
	if __ractx._ra8700a831Cond26() {
		__ractx._ra8700a831Then27()
	}
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Cond29() bool {
	return __ractx.v9 == LayerTree && __ractx.v10 != ""
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Step31() {
	__ractx.v12, __ractx.v13 = __ractx.v0.IsDir(__ractx.v10)
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Cond33() bool {
	return __ractx.v13 != nil || !__ractx.v12
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Then34() {
	{
		__ractx.t4, __ractx.t5 = __ractx.v3, cdNoSuch(__ractx.v2)
		panic(_ra8700a831Return)
	}
}
func (__ractx *_ra8700a831Ctx) _ra8700a831If32() {
	if __ractx._ra8700a831Cond33() {
		__ractx._ra8700a831Then34()
	}
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Then30() {
	__ractx._ra8700a831Step31()
	__ractx._ra8700a831If32()
}
func (__ractx *_ra8700a831Ctx) _ra8700a831If28() {
	if __ractx._ra8700a831Cond29() {
		__ractx._ra8700a831Then30()
	}
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Step35() {
	__ractx.v6 = __ractx.v8
}
func (__ractx *_ra8700a831Ctx) _ra8700a831SwitchDefault18() {
	__ractx._ra8700a831Step19()
	__ractx._ra8700a831If20()
	__ractx._ra8700a831Step24()
	__ractx._ra8700a831If25()
	__ractx._ra8700a831If28()
	__ractx._ra8700a831Step35()
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Case36() {
	if __ractx._ra8700a831Case15() {
		__ractx._ra8700a831CaseBody16()
		return
	} else {
		__ractx._ra8700a831SwitchDefault18()
	}
}
