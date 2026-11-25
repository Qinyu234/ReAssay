package store

func (__ractx *_ra634e7aaeCtx) _ra634e7aaeIf7() {
	__ractx._ra634e7aaeIfInit9()
	if __ractx._ra634e7aaeCond8() {
		__ractx._ra634e7aaeThen10()
	}
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeStep12() {
	__ractx.v5, __ractx.v3 = __ractx.v1.Resume(`/work/b`, "deepseek", "flash")
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeCond14() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeStep16() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeThen15() {
	__ractx._ra634e7aaeStep16()
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeIf13() {
	if __ractx._ra634e7aaeCond14() {
		__ractx._ra634e7aaeThen15()
	}
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeCond18() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeIfInit19() {
	__ractx.v6 = __ractx.v5.Append(Event{Role: "user", Content: "ask"},
		Event{Role: "assistant", Content: "answer", Input: 50, Cached: 10, Output: 7, TTFTMs: 100, Ms: 200})
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeStep21() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeThen20() {
	__ractx._ra634e7aaeStep21()
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeIf17() {
	__ractx._ra634e7aaeIfInit19()
	if __ractx._ra634e7aaeCond18() {
		__ractx._ra634e7aaeThen20()
	}
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeStep22() {
	__ractx.v7, __ractx.v3 = __ractx.v1.List()
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeCond24() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeStep26() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeThen25() {
	__ractx._ra634e7aaeStep26()
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeIf23() {
	if __ractx._ra634e7aaeCond24() {
		__ractx._ra634e7aaeThen25()
	}
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeCond28() bool {
	return len(__ractx.v7) != 2
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeStep30() {
	__ractx.v0.Fatalf("listed %d sessions, want 2", len(__ractx.v7))
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeThen29() {
	__ractx._ra634e7aaeStep30()
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeIf27() {
	if __ractx._ra634e7aaeCond28() {
		__ractx._ra634e7aaeThen29()
	}
}
func (__ractx *_ra634e7aaeCtx) _ra634e7aaeStep31() {
	__ractx.v8 = map[string]Summary{__ractx.v2.ID(): {Turns: 1,
		Input: 100, Cached: 40, Output: 20, TTFTMs: 300, Ms: 900},
		__ractx.v5.ID(): {Turns: 1, Input: 50, Cached: 10, Output: 7, TTFTMs: 100, Ms: 200}}
}
