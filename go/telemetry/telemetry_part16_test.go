package telemetry

func (__ractx *_ra4cba08beCtx) _ra4cba08beIf19() {
	__ractx._ra4cba08beIfInit21()
	if __ractx._ra4cba08beCond20() {
		__ractx._ra4cba08beThen22()
	}
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep24() {
	<-__ractx.v5
	__ractx.v6.Close()
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep25() {
	__ractx.v4.Close()
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beCond27() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beIfInit28() {
	__ractx.v9 = __ractx.v1.Close()
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep30() {
	__ractx.v0.Fatalf("Close A: %v", __ractx.v9)
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beThen29() {
	__ractx._ra4cba08beStep30()
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beIf26() {
	__ractx._ra4cba08beIfInit28()
	if __ractx._ra4cba08beCond27() {
		__ractx._ra4cba08beThen29()
	}
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beCond32() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beIfInit33() {
	__ractx.v10 = __ractx.v3.Close()
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep35() {
	__ractx.v0.Fatalf("Close B: %v", __ractx.v10)
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beThen34() {
	__ractx._ra4cba08beStep35()
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beIf31() {
	__ractx._ra4cba08beIfInit33()
	if __ractx._ra4cba08beCond32() {
		__ractx._ra4cba08beThen34()
	}
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep36() {
	__ractx.v11 = recordsByName(__ractx.v0, __ractx.v1.Path())
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep37() {
	__ractx.v12 = recordsByName(__ractx.v0, __ractx.v3.Path())
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep38() {
	__ractx.v13, __ractx.v14 = __ractx.v11["call-b"]
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beCond40() bool {
	return !__ractx.v14
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep42() {
	__ractx.v0.Fatalf("A is missing the call-b span: %v", __ractx.v11)
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beThen41() {
	__ractx._ra4cba08beStep42()
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beIf39() {
	if __ractx._ra4cba08beCond40() {
		__ractx._ra4cba08beThen41()
	}
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep43() {
	__ractx.v15, __ractx.v14 = __ractx.v12["b.http"]
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beCond45() bool {
	return !__ractx.v14
}
