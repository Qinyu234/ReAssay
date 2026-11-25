package executor

import (
	"fmt"
	"reassay/hlc"
	"time"
)

func (__ractx *_ra81cb43feCtx) _ra81cb43feIf13() {
	if __ractx._ra81cb43feCond14() {
		__ractx._ra81cb43feThen15()
	}
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feStep16() {
	__ractx.v7, __ractx.v4 = hlc.Open(__ractx.v3.World().State())
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feCond18() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feThen19() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("executor: cannot open logical clock: %w", __ractx.v4)
		panic(_ra81cb43feReturn)
	}
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feIf17() {
	if __ractx._ra81cb43feCond18() {
		__ractx._ra81cb43feThen19()
	}
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feStep20() {
	__ractx.v6.Clock = __ractx.v7
	__ractx.v8 = __ractx.v0.Now
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feCond22() bool {
	return __ractx.v8 == nil
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feStep24() {
	__ractx.v8 = time.Now
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feThen23() {
	__ractx._ra81cb43feStep24()
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feIf21() {
	if __ractx._ra81cb43feCond22() {
		__ractx._ra81cb43feThen23()
	}
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feStep25() {
	__ractx.v9 = &Executor{world: __ractx.v3.World(),
		chain: __ractx.v3.Chain(), fs: __ractx.v6, clock: __ractx.v7,
		now: __ractx.v8, allowIrreversible: __ractx.v0.AllowIrreversible}
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feCond27() bool {
	return __ractx.v0.Capability != nil
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feStep29() {
	__ractx.v10 = *__ractx.v0.Capability
	__ractx.v9.capability = &__ractx.v10
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feThen28() {
	__ractx._ra81cb43feStep29()
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feIf26() {
	if __ractx._ra81cb43feCond27() {
		__ractx._ra81cb43feThen28()
	}
}
func (__ractx *_ra81cb43feCtx) execute() {
	__ractx._ra81cb43feIf1()
	__ractx._ra81cb43feStep4()
	__ractx._ra81cb43feIf5()
	__ractx._ra81cb43feStep8()
	__ractx._ra81cb43feIf9()
	__ractx._ra81cb43feStep12()
	__ractx._ra81cb43feIf13()
	__ractx._ra81cb43feStep16()
	__ractx._ra81cb43feIf17()
	__ractx._ra81cb43feStep20()
	__ractx._ra81cb43feIf21()
	__ractx._ra81cb43feStep25()
	__ractx._ra81cb43feIf26()
	{
		__ractx.t1, __ractx.t2 = __ractx.v9, nil
		panic(_ra81cb43feReturn)
	}
}

var _ra81cb43feReturn = &struct{}{}

type _ra81cb43feLoop struct {
	id        int
	breakLoop bool
}
