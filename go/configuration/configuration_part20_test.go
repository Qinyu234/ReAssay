package configuration_test

import "reassay/configuration"

func (__ractx *_ra951152feCtx) _ra951152feStep10() {
	__ractx.v7 = configuration.Component{Kind: "persona", ID: "persona_architect", Version: "7"}
}
func (__ractx *_ra951152feCtx) _ra951152feCond12() bool {
	return len(__ractx.v5.Components) == 0 || __ractx.v5.Components[len(__ractx.v5.Components)-1] != __ractx.v7
}
func (__ractx *_ra951152feCtx) _ra951152feStep14() {
	__ractx.v0.Fatalf("persona component not read back on Create: %+v", __ractx.v5.Components)
}
func (__ractx *_ra951152feCtx) _ra951152feThen13() {
	__ractx._ra951152feStep14()
}
func (__ractx *_ra951152feCtx) _ra951152feIf11() {
	if __ractx._ra951152feCond12() {
		__ractx._ra951152feThen13()
	}
}
func (__ractx *_ra951152feCtx) _ra951152feStep15() {
	__ractx.v8 = fullRevision()
}
func (__ractx *_ra951152feCtx) _ra951152feStep16() {
	__ractx.v8.Components = []configuration.Component{{Kind: "persona", ID: "persona_reviewer", Version: "9"}}
}
func (__ractx *_ra951152feCtx) _ra951152feStep17() {
	__ractx.v9, __ractx.v10, __ractx.v6 = __ractx.v2.Publish(__ractx.v4.ID, 1, "Persona v2", __ractx.v8)
}
func (__ractx *_ra951152feCtx) _ra951152feCond19() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra951152feCtx) _ra951152feStep21() {
	__ractx.v0.Fatalf("Publish with persona component: %v", __ractx.v6)
}
func (__ractx *_ra951152feCtx) _ra951152feThen20() {
	__ractx._ra951152feStep21()
}
func (__ractx *_ra951152feCtx) _ra951152feIf18() {
	if __ractx._ra951152feCond19() {
		__ractx._ra951152feThen20()
	}
}
func (__ractx *_ra951152feCtx) _ra951152feCond23() bool {
	return __ractx.v9.LatestRevision != 2 || __ractx.v10.Revision != 2
}
func (__ractx *_ra951152feCtx) _ra951152feStep25() {
	__ractx.v0.Fatalf("published = %+v revision = %+v", __ractx.v9, __ractx.v10)
}
func (__ractx *_ra951152feCtx) _ra951152feThen24() {
	__ractx._ra951152feStep25()
}
func (__ractx *_ra951152feCtx) _ra951152feIf22() {
	if __ractx._ra951152feCond23() {
		__ractx._ra951152feThen24()
	}
}
func (__ractx *_ra951152feCtx) _ra951152feStep26() {
	__ractx.v11 = configuration.Component{Kind: "persona", ID: "persona_reviewer", Version: "9"}
}
func (__ractx *_ra951152feCtx) _ra951152feCond28() bool {
	return len(__ractx.v10.Components) != 1 || __ractx.v10.Components[0] != __ractx.v11
}
func (__ractx *_ra951152feCtx) _ra951152feStep30() {
	__ractx.v0.Fatalf("persona component not read back on Publish: %+v", __ractx.v10.Components)
}
func (__ractx *_ra951152feCtx) _ra951152feThen29() {
	__ractx._ra951152feStep30()
}
func (__ractx *_ra951152feCtx) _ra951152feIf27() {
	if __ractx._ra951152feCond28() {
		__ractx._ra951152feThen29()
	}
}
func (__ractx *_ra951152feCtx) _ra951152feCond32() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra951152feCtx) _ra951152feIfInit33() {
	__ractx.v12 = __ractx.v2.Close()
}
