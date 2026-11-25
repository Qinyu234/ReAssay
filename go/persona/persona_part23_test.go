package persona

import (
	"encoding/json"
	"os"
)

func (__ractx *_ra79b106a1Ctx) _ra79b106a1Step1() {
	__ractx.v1, __ractx.v2 = openCatalog(__ractx.v0)
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Step2() {
	__ractx.v3 = Persona{ID: "general", Name: "General", Prompt: "directly edited hint", Revision: 2}
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Step3() {
	__ractx.v4 = storedCatalog{Version: storageVersion,
		Personas: []personaRecord{{ID: "general",
			Revisions: []Persona{{ID: "general", Name: "General", Prompt: "old hint", Revision: 1}, __ractx.v3}}}}
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Step4() {
	__ractx.v5, __ractx.v6 = json.Marshal(__ractx.v4)
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Cond6() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Step8() {
	__ractx.v0.Fatalf("encode catalog: %v", __ractx.v6)
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Then7() {
	__ractx._ra79b106a1Step8()
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1If5() {
	if __ractx._ra79b106a1Cond6() {
		__ractx._ra79b106a1Then7()
	}
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Cond10() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1IfInit11() {
	__ractx.v7 = os.WriteFile(__ractx.v2, __ractx.v5, 0o600)
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Step13() {
	__ractx.v0.Fatalf("write the catalog directly: %v", __ractx.v7)
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Then12() {
	__ractx._ra79b106a1Step13()
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1If9() {
	__ractx._ra79b106a1IfInit11()
	if __ractx._ra79b106a1Cond10() {
		__ractx._ra79b106a1Then12()
	}
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Cond15() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1IfInit16() {
	__ractx.v8 = __ractx.v1.Reload()
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Step18() {
	__ractx.v0.Fatalf("reload: %v", __ractx.v8)
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Then17() {
	__ractx._ra79b106a1Step18()
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1If14() {
	__ractx._ra79b106a1IfInit16()
	if __ractx._ra79b106a1Cond15() {
		__ractx._ra79b106a1Then17()
	}
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Step19() {
	__ractx.v9, __ractx.v6 = __ractx.v1.Persona("general", 0)
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Cond21() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Step23() {
	__ractx.v0.Fatalf("cannot read the persona after reload: %v", __ractx.v6)
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Then22() {
	__ractx._ra79b106a1Step23()
}
