package kernel

func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIf13() {
	__ractx._ra1a46dc6dIfInit15()
	if __ractx._ra1a46dc6dCond14() {
		__ractx._ra1a46dc6dThen16()
	}
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dStep18() {
	__ractx.v7, __ractx.v8 = __ractx.v1.Reconcile(Meta{Actor: ActorExternal})
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dCond20() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dStep22() {
	__ractx.v0.Fatalf("Reconcile: %v", __ractx.v8)
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dThen21() {
	__ractx._ra1a46dc6dStep22()
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIf19() {
	if __ractx._ra1a46dc6dCond20() {
		__ractx._ra1a46dc6dThen21()
	}
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dCond24() bool {
	return _raAny(func() bool {
		return __ractx.v7.Created
	}, func() bool {
		return __ractx.v7.Pairs != 1
	}, func() bool {
		return __ractx.v7.Changed != 1
	}, func() bool {
		return __ractx.v7.Added != 0
	}, func() bool {
		return __ractx.v7.Removed != 0
	})
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dStep26() {
	__ractx.v0.Fatalf("reconcile result = %+v", __ractx.v7)
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dThen25() {
	__ractx._ra1a46dc6dStep26()
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIf23() {
	if __ractx._ra1a46dc6dCond24() {
		__ractx._ra1a46dc6dThen25()
	}
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dCond28() bool {
	return __ractx.v7.Seq == 0 || __ractx.v7.Hash == ""
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dStep30() {
	__ractx.v0.Fatalf("reconciling should write one record: %+v", __ractx.v7)
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dThen29() {
	__ractx._ra1a46dc6dStep30()
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIf27() {
	if __ractx._ra1a46dc6dCond28() {
		__ractx._ra1a46dc6dThen29()
	}
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dStep31() {
	__ractx.v9, __ractx.v8 = __ractx.v1.Chain().Records()
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dCond33() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dStep35() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dThen34() {
	__ractx._ra1a46dc6dStep35()
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIf32() {
	if __ractx._ra1a46dc6dCond33() {
		__ractx._ra1a46dc6dThen34()
	}
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dStep36() {
	__ractx.v10 = __ractx.v9[len(__ractx.v9)-1]
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dCond38() bool {
	return __ractx.v10.Actor != string(ActorExternal)
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dStep40() {
	__ractx.v0.Fatalf("actor = %q, want %q", __ractx.v10.Actor, ActorExternal)
}
