package store

func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11If13() {
	if __ractx._rad9bb9e11Cond14() {
		__ractx._rad9bb9e11Then15()
	}
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Cond18() bool {
	return len(__ractx.v5.Events) != 2
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Step20() {
	__ractx.v0.Fatalf("read %d records", len(__ractx.v5.Events))
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Then19() {
	__ractx._rad9bb9e11Step20()
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11If17() {
	if __ractx._rad9bb9e11Cond18() {
		__ractx._rad9bb9e11Then19()
	}
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Cond22() bool {
	return __ractx.v5.Events[0].Seq != 0 || __ractx.v5.Events[1].Seq != 1
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Step24() {
	__ractx.v0.Fatalf("seq should be densely numbered from 0: %d %d", __ractx.v5.Events[0].Seq, __ractx.v5.Events[1].Seq)
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Then23() {
	__ractx._rad9bb9e11Step24()
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11If21() {
	if __ractx._rad9bb9e11Cond22() {
		__ractx._rad9bb9e11Then23()
	}
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Cond26() bool {
	return __ractx.v5.Events[0].Time == 0 || __ractx.v5.Events[1].Time == 0
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Step28() {
	__ractx.v0.Fatal("time is not set")
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Then27() {
	__ractx._rad9bb9e11Step28()
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11If25() {
	if __ractx._rad9bb9e11Cond26() {
		__ractx._rad9bb9e11Then27()
	}
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Cond30() bool {
	return __ractx.v5.Events[0].Type != "message"
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Step32() {
	__ractx.v0.Fatalf("default type should be message, got %q", __ractx.v5.Events[0].Type)
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Then31() {
	__ractx._rad9bb9e11Step32()
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11If29() {
	if __ractx._rad9bb9e11Cond30() {
		__ractx._rad9bb9e11Then31()
	}
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Cond34() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11IfInit35() {
	__ractx.v8 = __ractx.v1.db.QueryRow(__ractx.v1.
		q("select payload from events where session_id = ? and seq = 0"), __ractx.v2.ID()).Scan(&__ractx.v7)
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Step37() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Then36() {
	__ractx._rad9bb9e11Step37()
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11If33() {
	__ractx._rad9bb9e11IfInit35()
	if __ractx._rad9bb9e11Cond34() {
		__ractx._rad9bb9e11Then36()
	}
}
