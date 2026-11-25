package persona

import "os"

func (__ractx *_ra8443b876Ctx) _ra8443b876If32() {
	if __ractx._ra8443b876Cond33() {
		__ractx._ra8443b876Then34()
	}
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Step36() {
	__ractx.v10, __ractx.v11 = os.Stat(__ractx.v2)
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Cond38() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Step40() {
	__ractx.v0.Fatalf("catalog file does not exist: %v", __ractx.v11)
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Then39() {
	__ractx._ra8443b876Step40()
}
func (__ractx *_ra8443b876Ctx) _ra8443b876If37() {
	if __ractx._ra8443b876Cond38() {
		__ractx._ra8443b876Then39()
	}
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Cond42() bool {
	return __ractx.v10.IsDir()
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Step44() {
	__ractx.v0.Fatal("the catalog path should be a file")
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Then43() {
	__ractx._ra8443b876Step44()
}
func (__ractx *_ra8443b876Ctx) _ra8443b876If41() {
	if __ractx._ra8443b876Cond42() {
		__ractx._ra8443b876Then43()
	}
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Step45() {
	__ractx.v12, __ractx.v11 = Open(__ractx.v2)
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Cond47() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Step49() {
	__ractx.v0.Fatalf("reopen: %v", __ractx.v11)
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Then48() {
	__ractx._ra8443b876Step49()
}
func (__ractx *_ra8443b876Ctx) _ra8443b876If46() {
	if __ractx._ra8443b876Cond47() {
		__ractx._ra8443b876Then48()
	}
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Cond51() bool {
	return len(__ractx.v12.ListSkills()) != 5 || len(__ractx.v12.ListPersonas()) != 3
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Step53() {
	__ractx.v0.Fatal("the default catalog should persist across reopen")
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Then52() {
	__ractx._ra8443b876Step53()
}
func (__ractx *_ra8443b876Ctx) _ra8443b876If50() {
	if __ractx._ra8443b876Cond51() {
		__ractx._ra8443b876Then52()
	}
}
