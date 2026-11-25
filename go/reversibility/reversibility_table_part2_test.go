package reversibility

import "reassay/world"

func (__ractx *_raed1b9193Ctx) _raed1b9193Loop13() {
	__ractx._raed1b9193If14()
	__ractx._raed1b9193Step18()
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Range11() {
	__ractx._raed1b9193RangeValue12()
	for _, __ractx.v4 = range __ractx.t16 {
		if _raed1b9193RunLoop(1, func() {
			__ractx._raed1b9193Loop13()
		}) {
			return
		}
	}
}
func (__ractx *_raed1b9193Ctx) _raed1b9193RangeValue20() {
	__ractx.t17 = __ractx.v2
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Cond23() bool {
	return !__ractx.v3[__ractx.v5]
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Step25() {
	__ractx.v0.Fatalf("%s is in the world vocabulary but not in the reversibility table", __ractx.v5)
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Then24() {
	__ractx._raed1b9193Step25()
}
func (__ractx *_raed1b9193Ctx) _raed1b9193If22() {
	if __ractx._raed1b9193Cond23() {
		__ractx._raed1b9193Then24()
	}
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Loop21() {
	__ractx._raed1b9193If22()
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Range19() {
	__ractx._raed1b9193RangeValue20()
	for _, __ractx.v5 = range __ractx.t17 {
		if _raed1b9193RunLoop(2, func() {
			__ractx._raed1b9193Loop21()
		}) {
			return
		}
	}
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Step26() {
	__ractx.v6 = []world.Kind{world.KindRedirect, world.KindRedirectAppend,
		world.KindSedSubst, world.KindSedInsert, world.KindSedDelete,
		world.KindSedRestore, world.KindSplice, world.KindSpliceRestore,
		world.KindUnlink, world.KindCp, world.KindMv, world.KindMkdir}
	__ractx.v7 = []world.Kind{world.KindRm, world.KindRmUndo, world.KindRmdir}
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Step27() {
	__ractx.v8 = []world.Kind{world.KindExtEffect, world.KindExtEffectUndo}
}
func (__ractx *_raed1b9193Ctx) _raed1b9193RangeValue29() {
	__ractx.t18 = __ractx.v6
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Cond32() bool {
	return __ractx.v10 != Reversible
}
func (__ractx *_raed1b9193Ctx) _raed1b9193IfInit33() {
	__ractx.v10 = ClassOf(__ractx.v9)
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Step35() {
	__ractx.v0.Fatalf("%s class = %s, want reversible", __ractx.v9, __ractx.v10)
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Then34() {
	__ractx._raed1b9193Step35()
}
func (__ractx *_raed1b9193Ctx) _raed1b9193If31() {
	__ractx._raed1b9193IfInit33()
	if __ractx._raed1b9193Cond32() {
		__ractx._raed1b9193Then34()
	}
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Loop30() {
	__ractx._raed1b9193If31()
}
