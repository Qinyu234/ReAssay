package store

import "encoding/json"

func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3If2() {
	if __ractx._rac85f5bd3Cond3() {
		__ractx._rac85f5bd3Then4()
	}
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3Cond6() bool {
	return __ractx.v3.Next()
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3Cond9() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3IfInit10() {
	__ractx.v8 = __ractx.v3.Scan(&__ractx.v6.rowid, &__ractx.v7)
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3Then11() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v8
		panic(_rac85f5bd3Return)
	}
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3If8() {
	__ractx._rac85f5bd3IfInit10()
	if __ractx._rac85f5bd3Cond9() {
		__ractx._rac85f5bd3Then11()
	}
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3Cond13() bool {
	return __ractx.v10 != nil
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3IfInit14() {
	__ractx.v10 = json.Unmarshal([]byte(__ractx.v7), &__ractx.v9)
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3Then15() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v10
		panic(_rac85f5bd3Return)
	}
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3If12() {
	__ractx._rac85f5bd3IfInit14()
	if __ractx._rac85f5bd3Cond13() {
		__ractx._rac85f5bd3Then15()
	}
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3Step16() {
	__ractx.v6.id = __ractx.v9.ID
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3Cond18() bool {
	return __ractx.v6.id != ""
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3Step20() {
	__ractx.v5 = append(__ractx.v5, __ractx.v6)
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3Then19() {
	__ractx._rac85f5bd3Step20()
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3If17() {
	if __ractx._rac85f5bd3Cond18() {
		__ractx._rac85f5bd3Then19()
	}
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3Loop7() {
	{
		__ractx.v6 = *new(eventIDUpdate)
	}
	{
		__ractx.v7 = *new(string)
	}
	__ractx._rac85f5bd3If8()
	{
		__ractx.v9 = *new(Event)
	}
	__ractx._rac85f5bd3If12()
	__ractx._rac85f5bd3Step16()
	__ractx._rac85f5bd3If17()
}
func (__ractx *_rac85f5bd3Ctx) _rac85f5bd3For5() {
	for __ractx._rac85f5bd3Cond6() {
		if _rac85f5bd3RunLoop(1, func() {
			__ractx._rac85f5bd3Loop7()
		}) {
			return
		}
	}
}
