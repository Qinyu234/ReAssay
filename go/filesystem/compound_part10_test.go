package filesystem

import "strings"

func (__ractx *_ra85ee1307Ctx) _ra85ee1307Cond8() bool {
	return __ractx.v5 != nil || __ractx.v4 != "deep\n"
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307IfInit9() {
	__ractx.v4, __ractx.v5 = __ractx.v2.Read("a/b/z.txt")
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Step11() {
	__ractx.v0.Fatalf("a/b/z.txt = %q, %v", __ractx.v4, __ractx.v5)
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Then10() {
	__ractx._ra85ee1307Step11()
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307If7() {
	__ractx._ra85ee1307IfInit9()
	if __ractx._ra85ee1307Cond8() {
		__ractx._ra85ee1307Then10()
	}
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Step12() {
	__ractx.v6 = strings.Split(strings.TrimSpace(__ractx.v3.Output), "\n")
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Cond14() bool {
	return len(__ractx.v6) != 2
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Step16() {
	__ractx.v0.Fatalf("output = %q", __ractx.v3.Output)
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Then15() {
	__ractx._ra85ee1307Step16()
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307If13() {
	if __ractx._ra85ee1307Cond14() {
		__ractx._ra85ee1307Then15()
	}
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Cond18() bool {
	return __ractx.v6[0] != __ractx.v7
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307IfInit19() {
	__ractx.v7 = "/alice/proj/a/b"
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Step21() {
	__ractx.v0.Fatalf("inner pwd = %q, want %q", __ractx.v6[0], __ractx.v7)
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Then20() {
	__ractx._ra85ee1307Step21()
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307If17() {
	__ractx._ra85ee1307IfInit19()
	if __ractx._ra85ee1307Cond18() {
		__ractx._ra85ee1307Then20()
	}
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Cond23() bool {
	return __ractx.v6[1] != "/alice/proj"
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Step25() {
	__ractx.v0.Fatalf("outer pwd = %q, want %q", __ractx.v6[1], "/alice/proj")
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Then24() {
	__ractx._ra85ee1307Step25()
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307If22() {
	if __ractx._ra85ee1307Cond23() {
		__ractx._ra85ee1307Then24()
	}
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Step26() {
	__ractx.v3 = runScript(__ractx.v0, __ractx.v1, "mkdir -p a && { ( cd a ); } ; pwd")
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Cond28() bool {
	return __ractx.v3.Cwd != "/alice/proj"
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Step30() {
	__ractx.v0.Fatalf("cwd = %q, want /alice/proj", __ractx.v3.Cwd)
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Then29() {
	__ractx._ra85ee1307Step30()
}
