package store

func (__ractx *_race22dce9Ctx) _race22dce9IfInit11() {
	__ractx.v6 = __ractx.v3.Append(Event{Type: "message",
		Role: "assistant", Content: "answer", Reasoning: 12,
		CostUSD: 0.125, PriceVersion: "2025-11"}, Event{Type: "compact",
		Dir: "in", Content: "compacted summary", Compact: __ractx.v5, Reasoning: 3, CostUSD: 0.5, PriceVersion: "2025-11"})
}
func (__ractx *_race22dce9Ctx) _race22dce9Step13() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_race22dce9Ctx) _race22dce9Then12() {
	__ractx._race22dce9Step13()
}
func (__ractx *_race22dce9Ctx) _race22dce9If9() {
	__ractx._race22dce9IfInit11()
	if __ractx._race22dce9Cond10() {
		__ractx._race22dce9Then12()
	}
}
func (__ractx *_race22dce9Ctx) _race22dce9Cond15() bool {
	return __ractx.v7 != nil
}
func (__ractx *_race22dce9Ctx) _race22dce9IfInit16() {
	__ractx.v7 = __ractx.v2.Close()
}
func (__ractx *_race22dce9Ctx) _race22dce9Step18() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_race22dce9Ctx) _race22dce9Then17() {
	__ractx._race22dce9Step18()
}
func (__ractx *_race22dce9Ctx) _race22dce9If14() {
	__ractx._race22dce9IfInit16()
	if __ractx._race22dce9Cond15() {
		__ractx._race22dce9Then17()
	}
}
func (__ractx *_race22dce9Ctx) _race22dce9Step19() {
	__ractx.v2 = openAt(__ractx.v0, __ractx.v1)
}
func (__ractx *_race22dce9Ctx) _race22dce9Step20() {
	__ractx.v8, __ractx.v4 = __ractx.v2.Load(__ractx.v3.ID())
}
func (__ractx *_race22dce9Ctx) _race22dce9Cond22() bool {
	return __ractx.v4 != nil
}
func (__ractx *_race22dce9Ctx) _race22dce9Step24() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_race22dce9Ctx) _race22dce9Then23() {
	__ractx._race22dce9Step24()
}
func (__ractx *_race22dce9Ctx) _race22dce9If21() {
	if __ractx._race22dce9Cond22() {
		__ractx._race22dce9Then23()
	}
}
func (__ractx *_race22dce9Ctx) _race22dce9Cond26() bool {
	return len(__ractx.v8.Events) != 2
}
func (__ractx *_race22dce9Ctx) _race22dce9Step28() {
	__ractx.v0.Fatalf("read %d events, want 2", len(__ractx.v8.Events))
}
func (__ractx *_race22dce9Ctx) _race22dce9Then27() {
	__ractx._race22dce9Step28()
}
func (__ractx *_race22dce9Ctx) _race22dce9If25() {
	if __ractx._race22dce9Cond26() {
		__ractx._race22dce9Then27()
	}
}
func (__ractx *_race22dce9Ctx) _race22dce9Step29() {
	__ractx.v9 = __ractx.v8.Events[0]
}
func (__ractx *_race22dce9Ctx) _race22dce9Cond31() bool {
	return _raAny(func() bool {
		return __ractx.v9.Reasoning != 12
	}, func() bool {
		return __ractx.v9.CostUSD != 0.125
	}, func() bool {
		return __ractx.v9.PriceVersion != "2025-11"
	})
}
