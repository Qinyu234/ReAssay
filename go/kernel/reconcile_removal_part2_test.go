package kernel

import "reassay/world"

func (__ractx *_raf6544002Ctx) _raf6544002Step17() {
	__ractx.v6, __ractx.v7 = __ractx.v1.Reconcile(Meta{Actor: ActorExternal})
}
func (__ractx *_raf6544002Ctx) _raf6544002Cond19() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raf6544002Ctx) _raf6544002Step21() {
	__ractx.v0.Fatalf("Reconcile: %v", __ractx.v7)
}
func (__ractx *_raf6544002Ctx) _raf6544002Then20() {
	__ractx._raf6544002Step21()
}
func (__ractx *_raf6544002Ctx) _raf6544002If18() {
	if __ractx._raf6544002Cond19() {
		__ractx._raf6544002Then20()
	}
}
func (__ractx *_raf6544002Ctx) _raf6544002Cond23() bool {
	return __ractx.v6.Removed != 1 || __ractx.v6.Pairs != 1
}
func (__ractx *_raf6544002Ctx) _raf6544002Step25() {
	__ractx.v0.Fatalf("reconcile result = %+v", __ractx.v6)
}
func (__ractx *_raf6544002Ctx) _raf6544002Then24() {
	__ractx._raf6544002Step25()
}
func (__ractx *_raf6544002Ctx) _raf6544002If22() {
	if __ractx._raf6544002Cond23() {
		__ractx._raf6544002Then24()
	}
}
func (__ractx *_raf6544002Ctx) _raf6544002Step26() {
	__ractx.v8, __ractx.v7 = __ractx.v1.Chain().Records()
}
func (__ractx *_raf6544002Ctx) _raf6544002Cond28() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raf6544002Ctx) _raf6544002Step30() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_raf6544002Ctx) _raf6544002Then29() {
	__ractx._raf6544002Step30()
}
func (__ractx *_raf6544002Ctx) _raf6544002If27() {
	if __ractx._raf6544002Cond28() {
		__ractx._raf6544002Then29()
	}
}
func (__ractx *_raf6544002Ctx) _raf6544002Step31() {
	__ractx.v9 = __ractx.v8[len(__ractx.v8)-1]
}
func (__ractx *_raf6544002Ctx) _raf6544002Cond33() bool {
	return __ractx.v10 != world.KindRm
}
func (__ractx *_raf6544002Ctx) _raf6544002IfInit34() {
	__ractx.v10 = __ractx.v9.Pairs[0].Forward.Kind
}
func (__ractx *_raf6544002Ctx) _raf6544002Step36() {
	__ractx.v0.Fatalf("forward instruction = %s, want %s", __ractx.v10, world.KindRm)
}
func (__ractx *_raf6544002Ctx) _raf6544002Then35() {
	__ractx._raf6544002Step36()
}
func (__ractx *_raf6544002Ctx) _raf6544002If32() {
	__ractx._raf6544002IfInit34()
	if __ractx._raf6544002Cond33() {
		__ractx._raf6544002Then35()
	}
}
func (__ractx *_raf6544002Ctx) _raf6544002Cond38() bool {
	return __ractx.v12 != nil
}
func (__ractx *_raf6544002Ctx) _raf6544002IfInit39() {
	_, __ractx.v11, __ractx.v12 = __ractx.v1.Interrupted()
}
func (__ractx *_raf6544002Ctx) _raf6544002Step41() {
	__ractx.v0.Fatal(__ractx.v12)
}
