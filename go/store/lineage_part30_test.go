package store

import (
	"encoding/json"
	"strings"
)

func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step54() {
	__ractx.v0.Fatal(__ractx.v14)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Then53() {
	__ractx._ra2d91bb40Step54()
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40If50() {
	__ractx._ra2d91bb40IfInit52()
	if __ractx._ra2d91bb40Cond51() {
		__ractx._ra2d91bb40Then53()
	}
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Cond56() bool {
	return _raAny(func() bool {
		return __ractx.v13.Child != ""
	}, func() bool {
		return __ractx.v13.Depth != 0
	}, func() bool {
		return __ractx.v13.Persona != ""
	}, func() bool {
		return __ractx.v13.Capability != ""
	}, func() bool {
		return __ractx.v13.Warning != ""
	}, func() bool {
		return __ractx.v13.Content != "legacy event"
	})
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step58() {
	__ractx.v0.Fatalf("legacy JSON decoded audit fields: %+v", __ractx.v13)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Then57() {
	__ractx._ra2d91bb40Step58()
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40If55() {
	if __ractx._ra2d91bb40Cond56() {
		__ractx._ra2d91bb40Then57()
	}
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step59() {
	__ractx.v15, __ractx.v4 = json.Marshal(Event{Type: "message", Role: "user", Content: "ask"})
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Cond61() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step63() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Then62() {
	__ractx._ra2d91bb40Step63()
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40If60() {
	if __ractx._ra2d91bb40Cond61() {
		__ractx._ra2d91bb40Then62()
	}
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40RangeValue65() {
	__ractx.t19 = []string{"child", "depth", "persona", "capability", "warning"}
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Cond68() bool {
	return strings.Contains(string(__ractx.v15), `"`+__ractx.v16+`"`)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step70() {
	__ractx.v0.Fatalf("zero-value field %s was written to JSON: %s", __ractx.v16, __ractx.v15)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Then69() {
	__ractx._ra2d91bb40Step70()
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40If67() {
	if __ractx._ra2d91bb40Cond68() {
		__ractx._ra2d91bb40Then69()
	}
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Loop66() {
	__ractx._ra2d91bb40If67()
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Range64() {
	__ractx._ra2d91bb40RangeValue65()
	for _, __ractx.v16 = range __ractx.t19 {
		if _ra2d91bb40RunLoop(2, func() {
			__ractx._ra2d91bb40Loop66()
		}) {
			return
		}
	}
}
