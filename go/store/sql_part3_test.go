package store

func (__ractx *_rac03fe994Ctx) _rac03fe994If3() {
	if __ractx._rac03fe994Cond4() {
		__ractx._rac03fe994Then5()
	}
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Cond8() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rac03fe994Ctx) _rac03fe994IfInit9() {
	__ractx.v4 = __ractx.v2.Append(Event{Role: "user", Content: "ask"})
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Step11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Then10() {
	__ractx._rac03fe994Step11()
}
func (__ractx *_rac03fe994Ctx) _rac03fe994If7() {
	__ractx._rac03fe994IfInit9()
	if __ractx._rac03fe994Cond8() {
		__ractx._rac03fe994Then10()
	}
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Step12() {
	__ractx.v5, __ractx.v3 = __ractx.v1.Resume(`/work/a`, "deepseek", "pro")
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Cond14() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Step16() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Then15() {
	__ractx._rac03fe994Step16()
}
func (__ractx *_rac03fe994Ctx) _rac03fe994If13() {
	if __ractx._rac03fe994Cond14() {
		__ractx._rac03fe994Then15()
	}
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Cond18() bool {
	return __ractx.v5.ID() == __ractx.v2.ID()
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Step20() {
	__ractx.v0.Fatal("switching models should start a new session")
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Then19() {
	__ractx._rac03fe994Step20()
}
func (__ractx *_rac03fe994Ctx) _rac03fe994If17() {
	if __ractx._rac03fe994Cond18() {
		__ractx._rac03fe994Then19()
	}
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Cond22() bool {
	return len(__ractx.v5.History()) != 0
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Step24() {
	__ractx.v0.Fatalf("a new session should not carry old history: %d records", len(__ractx.v5.History()))
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Then23() {
	__ractx._rac03fe994Step24()
}
func (__ractx *_rac03fe994Ctx) _rac03fe994If21() {
	if __ractx._rac03fe994Cond22() {
		__ractx._rac03fe994Then23()
	}
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Step25() {
	__ractx.v6, __ractx.v3 = __ractx.v1.Resume(`/work/a`, "deepseek", "flash")
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Cond27() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Step29() {
	__ractx.v0.Fatal(__ractx.v3)
}
