package llm

func (__ractx *_ra39aae050Ctx) _ra39aae050Step10() {
	__ractx.v0.Fatalf("path = %q", __ractx.v2.path)
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Then9() {
	__ractx._ra39aae050Step10()
}
func (__ractx *_ra39aae050Ctx) _ra39aae050If7() {
	if __ractx._ra39aae050Cond8() {
		__ractx._ra39aae050Then9()
	}
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Cond12() bool {
	return __ractx.v5 != "Bearer sk-test"
}
func (__ractx *_ra39aae050Ctx) _ra39aae050IfInit13() {
	__ractx.v5 = __ractx.v2.header.Get("Authorization")
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Step15() {
	__ractx.v0.Fatalf("auth header = %q", __ractx.v5)
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Then14() {
	__ractx._ra39aae050Step15()
}
func (__ractx *_ra39aae050Ctx) _ra39aae050If11() {
	__ractx._ra39aae050IfInit13()
	if __ractx._ra39aae050Cond12() {
		__ractx._ra39aae050Then14()
	}
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Step16() {
	__ractx.v6 = decodeBody(__ractx.v0, __ractx.v2.body)
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Step17() {
	__ractx.v7 = __ractx.v6["messages"].([]any)
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Cond19() bool {
	return len(__ractx.v7) != 2
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Step21() {
	__ractx.v0.Fatalf("system should be its own message, got %d", len(__ractx.v7))
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Then20() {
	__ractx._ra39aae050Step21()
}
func (__ractx *_ra39aae050Ctx) _ra39aae050If18() {
	if __ractx._ra39aae050Cond19() {
		__ractx._ra39aae050Then20()
	}
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Cond23() bool {
	return __ractx.v7[0].(map[string]any)["role"] != "system"
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Step25() {
	__ractx.v0.Fatalf("first message should be system: %v", __ractx.v7[0])
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Then24() {
	__ractx._ra39aae050Step25()
}
func (__ractx *_ra39aae050Ctx) _ra39aae050If22() {
	if __ractx._ra39aae050Cond23() {
		__ractx._ra39aae050Then24()
	}
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Cond27() bool {
	return __ractx.v3.Text != "hello" || __ractx.v3.Model != "deepseek-flash"
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Step29() {
	__ractx.v0.Fatalf("response parsing is wrong: %+v", __ractx.v3)
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Then28() {
	__ractx._ra39aae050Step29()
}
func (__ractx *_ra39aae050Ctx) _ra39aae050If26() {
	if __ractx._ra39aae050Cond27() {
		__ractx._ra39aae050Then28()
	}
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Cond31() bool {
	return _raAny(func() bool {
		return __ractx.v3.Usage.Input != 20
	}, func() bool {
		return __ractx.v3.Usage.CacheRead != 80
	}, func() bool {
		return __ractx.v3.Usage.Output != 7
	})
}
