package telemetry

func (__ractx *_raeccf1c57Ctx) _raeccf1c57Cond18() bool {
	return __ractx.v11 != nil
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57IfInit19() {
	__ractx.v11 = __ractx.v1.Close()
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step21() {
	__ractx.v0.Fatalf("Close: %v", __ractx.v11)
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Then20() {
	__ractx._raeccf1c57Step21()
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57If17() {
	__ractx._raeccf1c57IfInit19()
	if __ractx._raeccf1c57Cond18() {
		__ractx._raeccf1c57Then20()
	}
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step22() {
	__ractx.v12 = recordsByName(__ractx.v0, __ractx.v1.Path())
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Cond24() bool {
	return len(__ractx.v12) != 2
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step26() {
	__ractx.v0.Fatalf("span count = %d, want 2", len(__ractx.v12))
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Then25() {
	__ractx._raeccf1c57Step26()
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57If23() {
	if __ractx._raeccf1c57Cond24() {
		__ractx._raeccf1c57Then25()
	}
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step27() {
	__ractx.v13 = __ractx.v12["root"]
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step28() {
	__ractx.v14 = __ractx.v12["child"]
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Cond30() bool {
	return __ractx.v15 != __ractx.v5
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57IfInit31() {
	__ractx.v15 = stringField(__ractx.v0, __ractx.v14, "traceId")
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step33() {
	__ractx.v0.Fatalf("child traceId = %q, want %q", __ractx.v15, __ractx.v5)
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Then32() {
	__ractx._raeccf1c57Step33()
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57If29() {
	__ractx._raeccf1c57IfInit31()
	if __ractx._raeccf1c57Cond30() {
		__ractx._raeccf1c57Then32()
	}
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Cond35() bool {
	return __ractx.v16 != __ractx.v6
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57IfInit36() {
	__ractx.v16 = stringField(__ractx.v0, __ractx.v14, "parentSpanId")
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step38() {
	__ractx.v0.Fatalf("child parentSpanId = %q, want %q", __ractx.v16, __ractx.v6)
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Then37() {
	__ractx._raeccf1c57Step38()
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57If34() {
	__ractx._raeccf1c57IfInit36()
	if __ractx._raeccf1c57Cond35() {
		__ractx._raeccf1c57Then37()
	}
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Cond40() bool {
	return __ractx.v17 != __ractx.v10
}
