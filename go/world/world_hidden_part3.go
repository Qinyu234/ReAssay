package world

import (
	"os"
	"path/filepath"
)

func (__ractx *_raa92879a5Ctx) _raa92879a5Then12() {
	{
		__ractx.t2 = nil
		panic(_raa92879a5Return)
	}
}
func (__ractx *_raa92879a5Ctx) _raa92879a5If10() {
	if __ractx._raa92879a5Cond11() {
		__ractx._raa92879a5Then12()
	}
}
func (__ractx *_raa92879a5Ctx) _raa92879a5Then9() {
	__ractx._raa92879a5If10()
	{
		__ractx.t2 = __ractx.v6
		panic(_raa92879a5Return)
	}
}
func (__ractx *_raa92879a5Ctx) _raa92879a5If6() {
	__ractx._raa92879a5IfInit8()
	if __ractx._raa92879a5Cond7() {
		__ractx._raa92879a5Then9()
	}
}
func (__ractx *_raa92879a5Ctx) _raa92879a5Step13() {
	__ractx.v7, __ractx.v4 = os.ReadFile(__ractx.v3)
}
func (__ractx *_raa92879a5Ctx) _raa92879a5Cond15() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raa92879a5Ctx) _raa92879a5Then16() {
	{
		__ractx.t2 = __ractx.v4
		panic(_raa92879a5Return)
	}
}
func (__ractx *_raa92879a5Ctx) _raa92879a5If14() {
	if __ractx._raa92879a5Cond15() {
		__ractx._raa92879a5Then16()
	}
}
func (__ractx *_raa92879a5Ctx) _raa92879a5Cond18() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raa92879a5Ctx) _raa92879a5IfInit19() {
	_, __ractx.v8 = __ractx.v0.objects.put(__ractx.v7)
}
func (__ractx *_raa92879a5Ctx) _raa92879a5Then20() {
	{
		__ractx.t2 = __ractx.v8
		panic(_raa92879a5Return)
	}
}
func (__ractx *_raa92879a5Ctx) _raa92879a5If17() {
	__ractx._raa92879a5IfInit19()
	if __ractx._raa92879a5Cond18() {
		__ractx._raa92879a5Then20()
	}
}
func (__ractx *_raa92879a5Ctx) _raa92879a5Cond22() bool {
	return __ractx.v9 != nil
}
func (__ractx *_raa92879a5Ctx) _raa92879a5IfInit23() {
	__ractx.v9 = os.MkdirAll(filepath.Dir(__ractx.v5), 0o755)
}
func (__ractx *_raa92879a5Ctx) _raa92879a5Then24() {
	{
		__ractx.t2 = __ractx.v9
		panic(_raa92879a5Return)
	}
}
func (__ractx *_raa92879a5Ctx) _raa92879a5If21() {
	__ractx._raa92879a5IfInit23()
	if __ractx._raa92879a5Cond22() {
		__ractx._raa92879a5Then24()
	}
}
func (__ractx *_raa92879a5Ctx) _raa92879a5Cond26() bool {
	return __ractx.v10 != nil
}
func (__ractx *_raa92879a5Ctx) _raa92879a5IfInit27() {
	__ractx.v10 = os.Rename(__ractx.v3, __ractx.v5)
}
func (__ractx *_raa92879a5Ctx) _raa92879a5Cond30() bool {
	return __ractx.v11 != nil
}
