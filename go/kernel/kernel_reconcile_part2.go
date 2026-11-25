package kernel

import (
	"fmt"
	"reassay/world"
)

func (__ractx *_raaa02c83dCtx) _raaa02c83dStep16() {
	__ractx.v10 = "reconcile (human/IDE)"
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dThen15() {
	__ractx._raaa02c83dStep16()
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dIf13() {
	if __ractx._raaa02c83dCond14() {
		__ractx._raaa02c83dThen15()
	}
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dCond18() bool {
	return __ractx.v11 != nil
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dIfInit19() {
	__ractx.v11 = __ractx.v0.chain.Begin(__ractx.v10)
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dThen20() {
	{
		__ractx.t2, __ractx.t3 = __ractx.v9,
			fmt.Errorf("cannot leave an interrupt marker; leaving the world untouched: %w", __ractx.v11)
		panic(_raaa02c83dReturn)
	}
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dIf17() {
	__ractx._raaa02c83dIfInit19()
	if __ractx._raaa02c83dCond18() {
		__ractx._raaa02c83dThen20()
	}
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dStep21() {
	__ractx.v12 = __ractx.v1.Group
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dCond23() bool {
	return __ractx.v12 == ""
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dStep25() {
	__ractx.v12 = world.NewGroup()
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dThen24() {
	__ractx._raaa02c83dStep25()
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dIf22() {
	if __ractx._raaa02c83dCond23() {
		__ractx._raaa02c83dThen24()
	}
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dStep26() {
	__ractx.v13, __ractx.v6 = __ractx.v0.world.MergeExternal(__ractx.v4, __ractx.v7)
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dCond28() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dThen29() {
	{
		__ractx.t2, __ractx.t3 = __ractx.v9, __ractx.v6
		panic(_raaa02c83dReturn)
	}
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dIf27() {
	if __ractx._raaa02c83dCond28() {
		__ractx._raaa02c83dThen29()
	}
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dStep30() {
	__ractx.v9.Pairs = len(__ractx.v13)
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dCond32() bool {
	return len(__ractx.v13) == 0
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dThen33() {
	{
		__ractx.t2, __ractx.t3 = __ractx.v0.saveReconciledBaseline(__ractx.v7, __ractx.v9)
		panic(_raaa02c83dReturn)
	}
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dIf31() {
	if __ractx._raaa02c83dCond32() {
		__ractx._raaa02c83dThen33()
	}
}
