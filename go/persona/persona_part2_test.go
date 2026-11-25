package persona

func (__ractx *_ra8443b876Ctx) _ra8443b876Then16() {
	__ractx._ra8443b876Step17()
}
func (__ractx *_ra8443b876Ctx) _ra8443b876If14() {
	if __ractx._ra8443b876Cond15() {
		__ractx._ra8443b876Then16()
	}
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Loop9() {
	__ractx._ra8443b876If10()
	__ractx._ra8443b876If14()
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Range7() {
	__ractx._ra8443b876RangeValue8()
	for __ractx.v5, __ractx.v6 = range __ractx.t14 {
		if _ra8443b876RunLoop(1, func() {
			__ractx._ra8443b876Loop9()
		}) {
			return
		}
	}
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Step18() {
	__ractx.v7 = __ractx.v1.ListPersonas()
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Cond20() bool {
	return len(__ractx.v7) != 3
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Step22() {
	__ractx.v0.Fatalf("default persona count = %d, want 3", len(__ractx.v7))
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Then21() {
	__ractx._ra8443b876Step22()
}
func (__ractx *_ra8443b876Ctx) _ra8443b876If19() {
	if __ractx._ra8443b876Cond20() {
		__ractx._ra8443b876Then21()
	}
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Step23() {
	__ractx.v8 = map[string]Persona{}
}
func (__ractx *_ra8443b876Ctx) _ra8443b876RangeValue25() {
	__ractx.t15 = __ractx.v7
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Step27() {
	__ractx.v8[__ractx.v9.ID] = __ractx.v9
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Loop26() {
	__ractx._ra8443b876Step27()
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Range24() {
	__ractx._ra8443b876RangeValue25()
	for _, __ractx.v9 = range __ractx.t15 {
		if _ra8443b876RunLoop(2, func() {
			__ractx._ra8443b876Loop26()
		}) {
			return
		}
	}
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Cond29() bool {
	return len(__ractx.v8["general"].Skills) != 5 || len(__ractx.v8["implement"].Skills) != 5
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Step31() {
	__ractx.v0.Fatalf("general/implement should include all skills")
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Then30() {
	__ractx._ra8443b876Step31()
}
func (__ractx *_ra8443b876Ctx) _ra8443b876If28() {
	if __ractx._ra8443b876Cond29() {
		__ractx._ra8443b876Then30()
	}
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Cond33() bool {
	return len(__ractx.v8["review"].Skills) != 2
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Step35() {
	__ractx.v0.Fatalf("review should include only two skills")
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Then34() {
	__ractx._ra8443b876Step35()
}
