package world

import "fmt"

func (__ractx *_ra127a4e19Ctx) _ra127a4e19If14() {
	if __ractx._ra127a4e19Cond15() {
		__ractx._ra127a4e19Then16()
	}
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Cond18() bool {
	return !__ractx.v10
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Then19() {
	{
		__ractx.t5 = fmt.Errorf("deleted item %s has no bytes in the pre-run snapshot; refusing to record", __ractx.v8)
		panic(_ra127a4e19Return)
	}
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19If17() {
	if __ractx._ra127a4e19Cond18() {
		__ractx._ra127a4e19Then19()
	}
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Cond21() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19IfInit22() {
	__ractx.v12 = __ractx.v0.WriteBytes(__ractx.v8, __ractx.v9)
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Then23() {
	{
		__ractx.t5 = __ractx.v12
		panic(_ra127a4e19Return)
	}
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19If20() {
	__ractx._ra127a4e19IfInit22()
	if __ractx._ra127a4e19Cond21() {
		__ractx._ra127a4e19Then23()
	}
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Step24() {
	__ractx.v13, __ractx.v11 = applyOpPair(__ractx.v0, Op{Kind: KindRm, Path: __ractx.v8})
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Cond26() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Then27() {
	{
		__ractx.t5 = __ractx.v11
		panic(_ra127a4e19Return)
	}
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19If25() {
	if __ractx._ra127a4e19Cond26() {
		__ractx._ra127a4e19Then27()
	}
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Step28() {
	*__ractx.v4 = append(*__ractx.v4, __ractx.v13)
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Loop12() {
	__ractx._ra127a4e19Step13()
	__ractx._ra127a4e19If14()
	__ractx._ra127a4e19If17()
	__ractx._ra127a4e19If20()
	__ractx._ra127a4e19Step24()
	__ractx._ra127a4e19If25()
	__ractx._ra127a4e19Step28()
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Range10() {
	__ractx._ra127a4e19RangeValue11()
	for _, __ractx.v8 = range __ractx.t16 {
		if _ra127a4e19RunLoop(2, func() {
			__ractx._ra127a4e19Loop12()
		}) {
			return
		}
	}
}
func (__ractx *_ra127a4e19Ctx) execute() {
	__ractx._ra127a4e19Step1()
	__ractx._ra127a4e19Range2()
	__ractx._ra127a4e19Step9()
	__ractx._ra127a4e19Range10()
	{
		__ractx.t5 = nil
		panic(_ra127a4e19Return)
	}
}

var _ra127a4e19Return = &struct{}{}
