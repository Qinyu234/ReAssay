package store

func (__ractx *_ra36d3902Ctx) _ra36d3902Cond25() bool {
	return __ractx.v18 != nil
}
func (__ractx *_ra36d3902Ctx) _ra36d3902IfInit26() {
	_, __ractx.v18 = __ractx.v12.ExecContext(__ractx.v11,
		__ractx.v0.q(sqlInsertSession), __ractx.v5, __ractx.v3, __ractx.v4, __ractx.v1, __ractx.v2, __ractx.v6, __ractx.v6)
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Then27() {
	{
		__ractx.t9, __ractx.t10 = nil, __ractx.v18
		panic(_ra36d3902Return)
	}
}
func (__ractx *_ra36d3902Ctx) _ra36d3902If24() {
	__ractx._ra36d3902IfInit26()
	if __ractx._ra36d3902Cond25() {
		__ractx._ra36d3902Then27()
	}
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Cond29() bool {
	return __ractx.v19 != nil
}
func (__ractx *_ra36d3902Ctx) _ra36d3902IfInit30() {
	_, __ractx.v19 = __ractx.v12.ExecContext(__ractx.v11,
		__ractx.v0.q(sqlInsertMeta), __ractx.v5, __ractx.v16.parent, __ractx.v16.root, __ractx.v16.depth, __ractx.v16.kind)
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Then31() {
	{
		__ractx.t9, __ractx.t10 = nil, __ractx.v19
		panic(_ra36d3902Return)
	}
}
func (__ractx *_ra36d3902Ctx) _ra36d3902If28() {
	__ractx._ra36d3902IfInit30()
	if __ractx._ra36d3902Cond29() {
		__ractx._ra36d3902Then31()
	}
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Cond33() bool {
	return __ractx.v20 != nil
}
func (__ractx *_ra36d3902Ctx) _ra36d3902IfInit34() {
	__ractx.v20 = __ractx.v12.Commit()
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Then35() {
	{
		__ractx.t9, __ractx.t10 = nil, __ractx.v20
		panic(_ra36d3902Return)
	}
}
func (__ractx *_ra36d3902Ctx) _ra36d3902If32() {
	__ractx._ra36d3902IfInit34()
	if __ractx._ra36d3902Cond33() {
		__ractx._ra36d3902Then35()
	}
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Step36() {
	__ractx.v14 = true
}
func (__ractx *_ra36d3902Ctx) execute() {
	__ractx._ra36d3902Step1()
	__ractx._ra36d3902Step2()
	__ractx._ra36d3902If3()
	__ractx._ra36d3902Step6()
	{
		deferFn := func() {
			if !__ractx.v14 {
				__ractx.v12.Rollback()
			}
		}
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra36d3902If7()
	__ractx._ra36d3902Step14()
	__ractx._ra36d3902If15()
	__ractx._ra36d3902If19()
	__ractx._ra36d3902Step23()
	__ractx._ra36d3902If24()
	__ractx._ra36d3902If28()
	__ractx._ra36d3902If32()
	__ractx._ra36d3902Step36()
	{
		__ractx.t9, __ractx.t10 = __ractx.v17, nil
		panic(_ra36d3902Return)
	}
}

var _ra36d3902Return = &struct{}{}
