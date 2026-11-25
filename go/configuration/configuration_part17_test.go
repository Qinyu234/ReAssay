package configuration_test

import (
	"reassay/configuration"
	"strings"
)

func (__ractx *_ra348818c8Ctx) _ra348818c8Range3() {
	__ractx._ra348818c8RangeValue4()
	for _, __ractx.v3 = range __ractx.t11 {
		if _ra348818c8RunLoop(1, func() {
			__ractx._ra348818c8Loop5()
		}) {
			return
		}
	}
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Step7() {
	__ractx.v4, __ractx.v5 = __ractx.v1.List()
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Cond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Step11() {
	__ractx.v0.Fatalf("List: %v", __ractx.v5)
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Then10() {
	__ractx._ra348818c8Step11()
}
func (__ractx *_ra348818c8Ctx) _ra348818c8If8() {
	if __ractx._ra348818c8Cond9() {
		__ractx._ra348818c8Then10()
	}
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Cond13() bool {
	return len(__ractx.v4) != 0
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Step15() {
	__ractx.v0.Fatalf("invalid creates persisted %d configurations", len(__ractx.v4))
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Then14() {
	__ractx._ra348818c8Step15()
}
func (__ractx *_ra348818c8Ctx) _ra348818c8If12() {
	if __ractx._ra348818c8Cond13() {
		__ractx._ra348818c8Then14()
	}
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Step16() {
	__ractx.v6 = strings.Repeat("é", 80)
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Step17() {
	__ractx.v7, _, __ractx.v5 = __ractx.v1.Create(__ractx.v6,
		configuration.Revision{Provider: strings.Repeat("x", 200),
			Model: "", Persona: strings.Repeat("x", 200),
			Instructions: []string{strings.Repeat("x", 200)},
			Components: []configuration.Component{{Kind: "mcp",
				ID: strings.Repeat("x", 200), Version: ""}},
			Budget: configuration.Budget{ContextTokens: 0, MaxSteps: 10000,
				Concurrency: 10000}, Params: configuration.Params{Temperature: 2, MaxOutput: 0, Thinking: ""}})
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Cond19() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Step21() {
	__ractx.v0.Fatalf("Create boundary values: %v", __ractx.v5)
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Then20() {
	__ractx._ra348818c8Step21()
}
func (__ractx *_ra348818c8Ctx) _ra348818c8If18() {
	if __ractx._ra348818c8Cond19() {
		__ractx._ra348818c8Then20()
	}
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Cond23() bool {
	return __ractx.v7.Name != __ractx.v6
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Step25() {
	__ractx.v0.Fatalf("name changed to %q", __ractx.v7.Name)
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Then24() {
	__ractx._ra348818c8Step25()
}
