package kernel

import "fmt"

func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Cond15() bool {
	return __ractx.v13 != nil
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0IfInit16() {
	__ractx.v13 = __ractx.v0.clock.Save()
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Then17() {
	{
		__ractx.t6, __ractx.t7 = __ractx.v5,
			fmt.Errorf("record appended to the chain, but the clock could not be persisted: %w", __ractx.v13)
		panic(_ra36e7f7c0Return)
	}
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0If14() {
	__ractx._ra36e7f7c0IfInit16()
	if __ractx._ra36e7f7c0Cond15() {
		__ractx._ra36e7f7c0Then17()
	}
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Cond19() bool {
	return __ractx.v14 != nil
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0IfInit20() {
	__ractx.v14 = __ractx.v0.chain.End()
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Then21() {
	{
		__ractx.t6, __ractx.t7 = __ractx.v5,
			fmt.Errorf("record appended to the chain, but the marker could not be removed: %w", __ractx.v14)
		panic(_ra36e7f7c0Return)
	}
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0If18() {
	__ractx._ra36e7f7c0IfInit20()
	if __ractx._ra36e7f7c0Cond19() {
		__ractx._ra36e7f7c0Then21()
	}
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Step22() {
	__ractx.v15, __ractx.v12 = __ractx.v0.world.SaveBaseline(__ractx.v3)
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Cond24() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Then25() {
	{
		__ractx.t6, __ractx.t7 = __ractx.v5,
			fmt.Errorf("record appended to the chain, but the baseline could not be persisted: %w", __ractx.v12)
		panic(_ra36e7f7c0Return)
	}
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0If23() {
	if __ractx._ra36e7f7c0Cond24() {
		__ractx._ra36e7f7c0Then25()
	}
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Step26() {
	__ractx.v5.Time = __ractx.v15
	__ractx.v5.Seq = __ractx.v11.Seq
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Step27() {
	__ractx.v5.Hash = __ractx.v11.Hash
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Step28() {
	__ractx.v5.Stamp = __ractx.v11.Stamp
}
func (__ractx *_ra36e7f7c0Ctx) execute() {
	__ractx._ra36e7f7c0Step1()
	__ractx._ra36e7f7c0If2()
	__ractx._ra36e7f7c0If6()
	__ractx._ra36e7f7c0Step10()
	__ractx._ra36e7f7c0If11()
	__ractx._ra36e7f7c0If14()
	__ractx._ra36e7f7c0If18()
	__ractx._ra36e7f7c0Step22()
	__ractx._ra36e7f7c0If23()
	__ractx._ra36e7f7c0Step26()
	__ractx._ra36e7f7c0Step27()
	__ractx._ra36e7f7c0Step28()
	{
		__ractx.t6, __ractx.t7 = __ractx.v5, nil
		panic(_ra36e7f7c0Return)
	}
}

var _ra36e7f7c0Return = &struct{}{}
