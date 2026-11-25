package persona

import "errors"

func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aThen10() {
	__ractx._ra83c7bf8aStep11()
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aIf7() {
	__ractx._ra83c7bf8aIfInit9()
	if __ractx._ra83c7bf8aCond8() {
		__ractx._ra83c7bf8aThen10()
	}
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aCond13() bool {
	return !errors.Is(__ractx.v4, ErrInvalid)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aIfInit14() {
	_, __ractx.v4 = __ractx.v1.Persona("Bad", 0)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aStep16() {
	__ractx.v0.Fatalf("invalid id = %v", __ractx.v4)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aThen15() {
	__ractx._ra83c7bf8aStep16()
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aIf12() {
	__ractx._ra83c7bf8aIfInit14()
	if __ractx._ra83c7bf8aCond13() {
		__ractx._ra83c7bf8aThen15()
	}
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aCond18() bool {
	return !errors.Is(__ractx.v5, ErrInvalid)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aIfInit19() {
	_, __ractx.v5 = __ractx.v1.PublishSkill(Skill{ID: "ok", Name: "", Instructions: "x"}, 0)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aStep21() {
	__ractx.v0.Fatalf("missing name = %v", __ractx.v5)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aThen20() {
	__ractx._ra83c7bf8aStep21()
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aIf17() {
	__ractx._ra83c7bf8aIfInit19()
	if __ractx._ra83c7bf8aCond18() {
		__ractx._ra83c7bf8aThen20()
	}
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aCond23() bool {
	return !errors.Is(__ractx.v6, ErrInvalid)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aIfInit24() {
	_, __ractx.v6 = __ractx.v1.PublishSkill(Skill{ID: "ok", Name: "x", Instructions: ""}, 0)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aStep26() {
	__ractx.v0.Fatalf("missing description = %v", __ractx.v6)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aThen25() {
	__ractx._ra83c7bf8aStep26()
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aIf22() {
	__ractx._ra83c7bf8aIfInit24()
	if __ractx._ra83c7bf8aCond23() {
		__ractx._ra83c7bf8aThen25()
	}
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aCond28() bool {
	return !errors.Is(__ractx.v7, ErrInvalid)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aIfInit29() {
	_, __ractx.v7 = __ractx.v1.PublishPersona(Persona{ID: "ok", Name: "x"}, 0)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aStep31() {
	__ractx.v0.Fatalf("missing prompt = %v", __ractx.v7)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aThen30() {
	__ractx._ra83c7bf8aStep31()
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aIf27() {
	__ractx._ra83c7bf8aIfInit29()
	if __ractx._ra83c7bf8aCond28() {
		__ractx._ra83c7bf8aThen30()
	}
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aCond33() bool {
	return !errors.Is(__ractx.v8, ErrInvalid)
}
