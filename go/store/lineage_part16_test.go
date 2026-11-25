package store

func (__ractx *_raa737b316Ctx) _raa737b316Cond51() bool {
	return __ractx.v12 == nil
}
func (__ractx *_raa737b316Ctx) _raa737b316IfInit52() {
	_, __ractx.v12 = __ractx.v1.CreateChild(`/work/root`, "deepseek", "flash", "s999", 1)
}
func (__ractx *_raa737b316Ctx) _raa737b316Step54() {
	__ractx.v0.Fatal("a child session was created for a missing parent session")
}
func (__ractx *_raa737b316Ctx) _raa737b316Then53() {
	__ractx._raa737b316Step54()
}
func (__ractx *_raa737b316Ctx) _raa737b316If50() {
	__ractx._raa737b316IfInit52()
	if __ractx._raa737b316Cond51() {
		__ractx._raa737b316Then53()
	}
}
func (__ractx *_raa737b316Ctx) _raa737b316Cond56() bool {
	return __ractx.v13 == nil
}
func (__ractx *_raa737b316Ctx) _raa737b316IfInit57() {
	_, __ractx.v13 = __ractx.v1.CreateChild(`/work/root`, "deepseek", "flash", "", 1)
}
func (__ractx *_raa737b316Ctx) _raa737b316Step59() {
	__ractx.v0.Fatal("a child session was created for an empty parent session")
}
func (__ractx *_raa737b316Ctx) _raa737b316Then58() {
	__ractx._raa737b316Step59()
}
func (__ractx *_raa737b316Ctx) _raa737b316If55() {
	__ractx._raa737b316IfInit57()
	if __ractx._raa737b316Cond56() {
		__ractx._raa737b316Then58()
	}
}
func (__ractx *_raa737b316Ctx) _raa737b316Cond61() bool {
	return __ractx.v14 == nil
}
func (__ractx *_raa737b316Ctx) _raa737b316IfInit62() {
	_, __ractx.v14 = __ractx.v1.CreateChild(`/work/root`, "deepseek", "flash", __ractx.v2.ID(), -1)
}
func (__ractx *_raa737b316Ctx) _raa737b316Step64() {
	__ractx.v0.Fatal("a child session was created at a negative depth")
}
func (__ractx *_raa737b316Ctx) _raa737b316Then63() {
	__ractx._raa737b316Step64()
}
func (__ractx *_raa737b316Ctx) _raa737b316If60() {
	__ractx._raa737b316IfInit62()
	if __ractx._raa737b316Cond61() {
		__ractx._raa737b316Then63()
	}
}
func (__ractx *_raa737b316Ctx) execute() {
	__ractx._raa737b316Step1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._raa737b316Step2()
	__ractx._raa737b316If3()
	__ractx._raa737b316If7()
	__ractx._raa737b316If12()
	__ractx._raa737b316If17()
	{
		__ractx.v7 = *new(int)
	}
	__ractx._raa737b316If22()
	__ractx._raa737b316If27()
	__ractx._raa737b316Step31()
	__ractx._raa737b316If32()
	__ractx._raa737b316If36()
	__ractx._raa737b316If40()
	__ractx._raa737b316If45()
	__ractx._raa737b316If50()
	__ractx._raa737b316If55()
	__ractx._raa737b316If60()
}

var _raa737b316Return = &struct{}{}

type _raa737b316Loop struct {
	id        int
	breakLoop bool
}
