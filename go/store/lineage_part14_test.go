package store

import "errors"

func (__ractx *_raa737b316Ctx) _raa737b316Then5() {
	__ractx._raa737b316Step6()
}
func (__ractx *_raa737b316Ctx) _raa737b316If3() {
	if __ractx._raa737b316Cond4() {
		__ractx._raa737b316Then5()
	}
}
func (__ractx *_raa737b316Ctx) _raa737b316Cond8() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raa737b316Ctx) _raa737b316IfInit9() {
	__ractx.v4 = __ractx.v2.Append(Event{Role: "user", Content: "ask one question first"})
}
func (__ractx *_raa737b316Ctx) _raa737b316Step11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_raa737b316Ctx) _raa737b316Then10() {
	__ractx._raa737b316Step11()
}
func (__ractx *_raa737b316Ctx) _raa737b316If7() {
	__ractx._raa737b316IfInit9()
	if __ractx._raa737b316Cond8() {
		__ractx._raa737b316Then10()
	}
}
func (__ractx *_raa737b316Ctx) _raa737b316Cond13() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raa737b316Ctx) _raa737b316IfInit14() {
	__ractx.v5 = __ractx.v2.Kill("finish")
}
func (__ractx *_raa737b316Ctx) _raa737b316Step16() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_raa737b316Ctx) _raa737b316Then15() {
	__ractx._raa737b316Step16()
}
func (__ractx *_raa737b316Ctx) _raa737b316If12() {
	__ractx._raa737b316IfInit14()
	if __ractx._raa737b316Cond13() {
		__ractx._raa737b316Then15()
	}
}
func (__ractx *_raa737b316Ctx) _raa737b316Cond18() bool {
	return !errors.Is(__ractx.v6, ErrKilled)
}
func (__ractx *_raa737b316Ctx) _raa737b316IfInit19() {
	_, __ractx.v6 = __ractx.v1.CreateChild(`/work/root`, "deepseek", "flash", __ractx.v2.ID(), 1)
}
func (__ractx *_raa737b316Ctx) _raa737b316Step21() {
	__ractx.v0.Fatalf("CreateChild on a killed parent session returned error = %v, want ErrKilled", __ractx.v6)
}
func (__ractx *_raa737b316Ctx) _raa737b316Then20() {
	__ractx._raa737b316Step21()
}
func (__ractx *_raa737b316Ctx) _raa737b316If17() {
	__ractx._raa737b316IfInit19()
	if __ractx._raa737b316Cond18() {
		__ractx._raa737b316Then20()
	}
}
func (__ractx *_raa737b316Ctx) _raa737b316Cond23() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raa737b316Ctx) _raa737b316IfInit24() {
	__ractx.v8 = __ractx.v1.db.QueryRow(__ractx.v1.q("select count(*) from sessions")).Scan(&__ractx.v7)
}
func (__ractx *_raa737b316Ctx) _raa737b316Step26() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_raa737b316Ctx) _raa737b316Then25() {
	__ractx._raa737b316Step26()
}
func (__ractx *_raa737b316Ctx) _raa737b316If22() {
	__ractx._raa737b316IfInit24()
	if __ractx._raa737b316Cond23() {
		__ractx._raa737b316Then25()
	}
}
