package reversibility

import "strings"

func (__ractx *_ra53920988Ctx) _ra53920988If15() {
	if __ractx._ra53920988Cond16() {
		__ractx._ra53920988Then17()
	}
}
func (__ractx *_ra53920988Ctx) _ra53920988Cond20() bool {
	return !__ractx.v2.NeedsCheckpoint
}
func (__ractx *_ra53920988Ctx) _ra53920988Step22() {
	__ractx.v0.Fatal("plans containing external effects must require a checkpoint")
}
func (__ractx *_ra53920988Ctx) _ra53920988Then21() {
	__ractx._ra53920988Step22()
}
func (__ractx *_ra53920988Ctx) _ra53920988If19() {
	if __ractx._ra53920988Cond20() {
		__ractx._ra53920988Then21()
	}
}
func (__ractx *_ra53920988Ctx) _ra53920988Cond24() bool {
	return len(__ractx.v2.Residuals) != 3
}
func (__ractx *_ra53920988Ctx) _ra53920988Step26() {
	__ractx.v0.Fatalf("residual count = %d, want 3 (1 conditional + 2 external paths)", len(__ractx.v2.Residuals))
}
func (__ractx *_ra53920988Ctx) _ra53920988Then25() {
	__ractx._ra53920988Step26()
}
func (__ractx *_ra53920988Ctx) _ra53920988If23() {
	if __ractx._ra53920988Cond24() {
		__ractx._ra53920988Then25()
	}
}
func (__ractx *_ra53920988Ctx) _ra53920988Step27() {
	__ractx.v3 = 0
}
func (__ractx *_ra53920988Ctx) _ra53920988RangeValue29() {
	__ractx.t7 = __ractx.v2.Residuals
}
func (__ractx *_ra53920988Ctx) _ra53920988Cond32() bool {
	return strings.HasPrefix(__ractx.v4, "conditional: ")
}
func (__ractx *_ra53920988Ctx) _ra53920988Then33() {
	panic(_ra53920988Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra53920988Ctx) _ra53920988If31() {
	if __ractx._ra53920988Cond32() {
		__ractx._ra53920988Then33()
	}
}
func (__ractx *_ra53920988Ctx) _ra53920988Step34() {
	__ractx.v3++
}
func (__ractx *_ra53920988Ctx) _ra53920988Cond36() bool {
	return !strings.Contains(__ractx.v4, "git/main") && !strings.Contains(__ractx.v4, "docker/image")
}
func (__ractx *_ra53920988Ctx) _ra53920988Step38() {
	__ractx.v0.Fatalf("external residual %q does not mention the path", __ractx.v4)
}
func (__ractx *_ra53920988Ctx) _ra53920988Then37() {
	__ractx._ra53920988Step38()
}
func (__ractx *_ra53920988Ctx) _ra53920988If35() {
	if __ractx._ra53920988Cond36() {
		__ractx._ra53920988Then37()
	}
}
func (__ractx *_ra53920988Ctx) _ra53920988Loop30() {
	__ractx._ra53920988If31()
	__ractx._ra53920988Step34()
	__ractx._ra53920988If35()
}
func (__ractx *_ra53920988Ctx) _ra53920988Range28() {
	__ractx._ra53920988RangeValue29()
	for _, __ractx.v4 = range __ractx.t7 {
		if _ra53920988RunLoop(1, func() {
			__ractx._ra53920988Loop30()
		}) {
			return
		}
	}
}
