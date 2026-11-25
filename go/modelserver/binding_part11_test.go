package modelserver_test

import "strings"

func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9If11() {
	__ractx._ra8cb6fde9IfInit13()
	if __ractx._ra8cb6fde9Cond12() {
		__ractx._ra8cb6fde9Then14()
	}
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Cond17() bool {
	return _raAny(func() bool {
		return __ractx.v12.Configuration == nil
	}, func() bool {
		return __ractx.v12.Configuration.ID !=
			__ractx.v4
	}, func() bool {
		return __ractx.v12.Configuration.Revision !=
			__ractx.v5.Revision
	}, func() bool {
		return __ractx.v12.Configuration.Digest != __ractx.v6
	})
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Step19() {
	__ractx.v0.Fatalf("the catalog response echoed configuration = %+v", __ractx.v12.Configuration)
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Then18() {
	__ractx._ra8cb6fde9Step19()
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9If16() {
	if __ractx._ra8cb6fde9Cond17() {
		__ractx._ra8cb6fde9Then18()
	}
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Step20() {
	__ractx.v14 = make([]string, 0, len(__ractx.v12.Tools))
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9RangeValue22() {
	__ractx.t18 = __ractx.v12.Tools
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Step24() {
	__ractx.v14 = append(__ractx.v14, __ractx.v15.Name)
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Loop23() {
	__ractx._ra8cb6fde9Step24()
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Range21() {
	__ractx._ra8cb6fde9RangeValue22()
	for _, __ractx.v15 = range __ractx.t18 {
		if _ra8cb6fde9RunLoop(1, func() {
			__ractx._ra8cb6fde9Loop23()
		}) {
			return
		}
	}
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Step25() {
	__ractx.v16 = []string{"bash", "write", "read"}
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Cond27() bool {
	return strings.Join(__ractx.v14, ",") != strings.Join(__ractx.v16, ",")
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Step29() {
	__ractx.v0.Fatalf("catalog tools = %v, want %v (in request order, keeping only "+
		"components with kind=tool)", __ractx.v14, __ractx.v16)
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Then28() {
	__ractx._ra8cb6fde9Step29()
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9If26() {
	if __ractx._ra8cb6fde9Cond27() {
		__ractx._ra8cb6fde9Then28()
	}
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Cond31() bool {
	return strings.Join(__ractx.v12.Unavailable, ",") != "alpha,grep,zeta"
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Step33() {
	__ractx.v0.Fatalf("unavailable = %v, want sorted order [alpha grep zeta]", __ractx.v12.Unavailable)
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Then32() {
	__ractx._ra8cb6fde9Step33()
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9If30() {
	if __ractx._ra8cb6fde9Cond31() {
		__ractx._ra8cb6fde9Then32()
	}
}
