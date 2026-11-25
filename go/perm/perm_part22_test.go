package perm

func (__ractx *_rabf50c199Ctx) _rabf50c199Then20() {
	__ractx._rabf50c199Step21()
}
func (__ractx *_rabf50c199Ctx) _rabf50c199If18() {
	if __ractx._rabf50c199Cond19() {
		__ractx._rabf50c199Then20()
	}
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Cond23() bool {
	return __ractx.v7 == nil
}
func (__ractx *_rabf50c199Ctx) _rabf50c199IfInit24() {
	_, __ractx.v7 = __ractx.v5.Narrow("", false)
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Step26() {
	__ractx.v0.Fatal("a parent capability without a session cannot be narrowed to " + "a child without a session either")
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Then25() {
	__ractx._rabf50c199Step26()
}
func (__ractx *_rabf50c199Ctx) _rabf50c199If22() {
	__ractx._rabf50c199IfInit24()
	if __ractx._rabf50c199Cond23() {
		__ractx._rabf50c199Then25()
	}
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Step27() {
	__ractx.v8, __ractx.v6 = __ractx.v5.Narrow("sess-child", false)
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Cond29() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Step31() {
	__ractx.v0.Fatalf("binding a child session to a parent capability without a ses"+
		"sion should be allowed: %v", __ractx.v6)
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Then30() {
	__ractx._rabf50c199Step31()
}
func (__ractx *_rabf50c199Ctx) _rabf50c199If28() {
	if __ractx._rabf50c199Cond29() {
		__ractx._rabf50c199Then30()
	}
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Cond33() bool {
	return __ractx.v8.Scope().SessionID != "sess-child"
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Step35() {
	__ractx.v0.Fatalf("session after binding = %q", __ractx.v8.Scope().SessionID)
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Then34() {
	__ractx._rabf50c199Step35()
}
func (__ractx *_rabf50c199Ctx) _rabf50c199If32() {
	if __ractx._rabf50c199Cond33() {
		__ractx._rabf50c199Then34()
	}
}
func (__ractx *_rabf50c199Ctx) execute() {
	__ractx._rabf50c199Step1()
	__ractx._rabf50c199If2()
	__ractx._rabf50c199If7()
	__ractx._rabf50c199If12()
	__ractx._rabf50c199Step17()
	__ractx._rabf50c199If18()
	__ractx._rabf50c199If22()
	__ractx._rabf50c199Step27()
	__ractx._rabf50c199If28()
	__ractx._rabf50c199If32()
}

var _rabf50c199Return = &struct{}{}

type _rabf50c199Loop struct {
	id        int
	breakLoop bool
}

func _rabf50c199RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
