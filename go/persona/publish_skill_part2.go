package persona

import "fmt"

func (__ractx *_rab1d27861Ctx) _rab1d27861Cond18() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rab1d27861Ctx) _rab1d27861IfInit19() {
	__ractx.v8 = __ractx.v0.saveLocked()
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Step21() {
	delete(__ractx.v0.skills, __ractx.v1.ID)
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Then20() {
	__ractx._rab1d27861Step21()
	{
		__ractx.t3, __ractx.t4 = Skill{}, __ractx.v8
		panic(_rab1d27861Return)
	}
}
func (__ractx *_rab1d27861Ctx) _rab1d27861If17() {
	__ractx._rab1d27861IfInit19()
	if __ractx._rab1d27861Cond18() {
		__ractx._rab1d27861Then20()
	}
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Then12() {
	__ractx._rab1d27861If13()
	__ractx._rab1d27861Step16()
	__ractx._rab1d27861If17()
	{
		__ractx.t3, __ractx.t4 = cloneSkill(__ractx.v7), nil
		panic(_rab1d27861Return)
	}
}
func (__ractx *_rab1d27861Ctx) _rab1d27861If10() {
	if __ractx._rab1d27861Cond11() {
		__ractx._rab1d27861Then12()
	}
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Cond23() bool {
	return int64(len(__ractx.v6)) != __ractx.v2
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Then24() {
	{
		__ractx.t3, __ractx.t4 = Skill{},
			fmt.Errorf("%w: latest revision of skill %q is %d, not %d", ErrConflict, __ractx.v1.ID, len(__ractx.v6), __ractx.v2)
		panic(_rab1d27861Return)
	}
}
func (__ractx *_rab1d27861Ctx) _rab1d27861If22() {
	if __ractx._rab1d27861Cond23() {
		__ractx._rab1d27861Then24()
	}
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Step25() {
	__ractx.v9 = cloneSkill(__ractx.v1)
	__ractx.v9.Revision = __ractx.v2 + 1
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Step26() {
	__ractx.v0.skills[__ractx.v1.ID] = append(__ractx.v6, __ractx.v9)
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Cond28() bool {
	return __ractx.v10 != nil
}
func (__ractx *_rab1d27861Ctx) _rab1d27861IfInit29() {
	__ractx.v10 = __ractx.v0.saveLocked()
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Step31() {
	__ractx.v0.skills[__ractx.v1.ID] = __ractx.v6
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Then30() {
	__ractx._rab1d27861Step31()
	{
		__ractx.t3, __ractx.t4 = Skill{}, __ractx.v10
		panic(_rab1d27861Return)
	}
}
func (__ractx *_rab1d27861Ctx) _rab1d27861If27() {
	__ractx._rab1d27861IfInit29()
	if __ractx._rab1d27861Cond28() {
		__ractx._rab1d27861Then30()
	}
}
