package bash

import (
	"reassay/world"
	"strings"
)

func (__ractx *_ra90f58311Ctx) _ra90f58311If2() {
	if __ractx._ra90f58311Cond3() {
		__ractx._ra90f58311Then4()
	}
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Step5() {
	__ractx.v8 = __ractx.v2
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Cond7() bool {
	return __ractx.v8 == ""
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Step9() {
	__ractx.v8 = "."
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Then8() {
	__ractx._ra90f58311Step9()
}
func (__ractx *_ra90f58311Ctx) _ra90f58311If6() {
	if __ractx._ra90f58311Cond7() {
		__ractx._ra90f58311Then8()
	}
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Case11() bool {
	return __ractx.t11 == "git"
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Cond14() bool {
	return _raAll(func() bool {
		return __ractx.v3.valid
	}, func() bool {
		return __ractx.v4.valid
	}, func() bool {
		return (__ractx.v3.head !=
			__ractx.v4.head || __ractx.v3.dirty != __ractx.v4.dirty)
	})
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Step16() {
	__ractx.v9 = append(__ractx.v9, gitEffect(__ractx.v8, __ractx.v3, __ractx.v4))
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Then15() {
	__ractx._ra90f58311Step16()
}
func (__ractx *_ra90f58311Ctx) _ra90f58311If13() {
	if __ractx._ra90f58311Cond14() {
		__ractx._ra90f58311Then15()
	}
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Cond18() bool {
	return hasWord(__ractx.v1, "push")
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Step20() {
	__ractx.v9 = append(__ractx.v9, world.Effect{Tier: 2,
		Resource: "git", Identity: strings.Join(__ractx.v1, " "),
		Why: "push sends commits to a remote: we cannot see what the remot" +
			"e receives or who pulls it, and we cannot take it back"})
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Then19() {
	__ractx._ra90f58311Step20()
}
func (__ractx *_ra90f58311Ctx) _ra90f58311If17() {
	if __ractx._ra90f58311Cond18() {
		__ractx._ra90f58311Then19()
	}
}
func (__ractx *_ra90f58311Ctx) _ra90f58311CaseBody12() {
	__ractx._ra90f58311If13()
	__ractx._ra90f58311If17()
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Case21() bool {
	return __ractx.t11 == "docker"
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Cond24() bool {
	return _raAll(func() bool {
		return __ractx.v3.valid
	}, func() bool {
		return __ractx.v4.valid
	}, func() bool {
		return (__ractx.v3.images !=
			__ractx.v4.images || __ractx.v3.containers != __ractx.v4.containers)
	})
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Step26() {
	__ractx.v9 = append(__ractx.v9, dockerEffect(__ractx.v3, __ractx.v4))
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Then25() {
	__ractx._ra90f58311Step26()
}
func (__ractx *_ra90f58311Ctx) _ra90f58311If23() {
	if __ractx._ra90f58311Cond24() {
		__ractx._ra90f58311Then25()
	}
}
func (__ractx *_ra90f58311Ctx) _ra90f58311CaseBody22() {
	__ractx._ra90f58311If23()
}
