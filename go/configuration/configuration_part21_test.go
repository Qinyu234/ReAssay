package configuration_test

func (__ractx *_ra951152feCtx) _ra951152feStep35() {
	__ractx.v0.Fatalf("Close: %v", __ractx.v12)
}
func (__ractx *_ra951152feCtx) _ra951152feThen34() {
	__ractx._ra951152feStep35()
}
func (__ractx *_ra951152feCtx) _ra951152feIf31() {
	__ractx._ra951152feIfInit33()
	if __ractx._ra951152feCond32() {
		__ractx._ra951152feThen34()
	}
}
func (__ractx *_ra951152feCtx) _ra951152feStep36() {
	__ractx.v13 = openStore(__ractx.v0, __ractx.v1)
}
func (__ractx *_ra951152feCtx) _ra951152feStep37() {
	_, __ractx.v14, __ractx.v6 = __ractx.v13.Get(__ractx.v4.ID)
}
func (__ractx *_ra951152feCtx) _ra951152feCond39() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra951152feCtx) _ra951152feStep41() {
	__ractx.v0.Fatalf("Get after reopen: %v", __ractx.v6)
}
func (__ractx *_ra951152feCtx) _ra951152feThen40() {
	__ractx._ra951152feStep41()
}
func (__ractx *_ra951152feCtx) _ra951152feIf38() {
	if __ractx._ra951152feCond39() {
		__ractx._ra951152feThen40()
	}
}
func (__ractx *_ra951152feCtx) _ra951152feCond43() bool {
	return len(__ractx.v14.Components) != 1 || __ractx.v14.Components[0] != __ractx.v11
}
func (__ractx *_ra951152feCtx) _ra951152feStep45() {
	__ractx.v0.Fatalf("persona component not read back after reopen: %+v", __ractx.v14.Components)
}
func (__ractx *_ra951152feCtx) _ra951152feThen44() {
	__ractx._ra951152feStep45()
}
func (__ractx *_ra951152feCtx) _ra951152feIf42() {
	if __ractx._ra951152feCond43() {
		__ractx._ra951152feThen44()
	}
}
func (__ractx *_ra951152feCtx) _ra951152feStep46() {
	__ractx.v15, __ractx.v6 = __ractx.v13.Revision(__ractx.v4.ID, 1)
}
func (__ractx *_ra951152feCtx) _ra951152feCond48() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra951152feCtx) _ra951152feStep50() {
	__ractx.v0.Fatalf("Revision 1 after reopen: %v", __ractx.v6)
}
func (__ractx *_ra951152feCtx) _ra951152feThen49() {
	__ractx._ra951152feStep50()
}
func (__ractx *_ra951152feCtx) _ra951152feIf47() {
	if __ractx._ra951152feCond48() {
		__ractx._ra951152feThen49()
	}
}
func (__ractx *_ra951152feCtx) _ra951152feCond52() bool {
	return len(__ractx.v15.Components) == 0 || __ractx.v15.Components[len(__ractx.v15.Components)-1] != __ractx.v7
}
func (__ractx *_ra951152feCtx) _ra951152feStep54() {
	__ractx.v0.Fatalf("revision 1 persona component changed: %+v", __ractx.v15.Components)
}
func (__ractx *_ra951152feCtx) _ra951152feThen53() {
	__ractx._ra951152feStep54()
}
func (__ractx *_ra951152feCtx) _ra951152feIf51() {
	if __ractx._ra951152feCond52() {
		__ractx._ra951152feThen53()
	}
}
