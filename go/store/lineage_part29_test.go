package store

import (
	"encoding/json"
	"strings"
)

func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40If29() {
	if __ractx._ra2d91bb40Cond30() {
		__ractx._ra2d91bb40Then31()
	}
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step33() {
	__ractx.v9 = __ractx.v8.Events[0]
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Cond35() bool {
	return _raAny(func() bool {
		return __ractx.v9.Child != __ractx.v5.ID()
	}, func() bool {
		return __ractx.v9.Depth !=
			1
	}, func() bool {
		return __ractx.v9.Persona != "reviewer"
	}, func() bool {
		return __ractx.v9.Capability !=
			"digest-abc"
	}, func() bool {
		return __ractx.v9.Warning != "some capabilities were narrowed"
	})
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step37() {
	__ractx.v0.Fatalf("audit fields lost: %+v", __ractx.v9)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Then36() {
	__ractx._ra2d91bb40Step37()
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40If34() {
	if __ractx._ra2d91bb40Cond35() {
		__ractx._ra2d91bb40Then36()
	}
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Cond39() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40IfInit40() {
	__ractx.v11 = __ractx.v2.db.QueryRow(__ractx.v2.
		q("select payload from events where session_id = ? and seq = 0"), __ractx.v3.ID()).Scan(&__ractx.v10)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step42() {
	__ractx.v0.Fatal(__ractx.v11)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Then41() {
	__ractx._ra2d91bb40Step42()
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40If38() {
	__ractx._ra2d91bb40IfInit40()
	if __ractx._ra2d91bb40Cond39() {
		__ractx._ra2d91bb40Then41()
	}
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40RangeValue44() {
	__ractx.t18 = []string{`"child":"` + __ractx.v5.ID() + `"`,
		`"depth":1`, `"persona":"reviewer"`, `"capability":"digest-abc"`, `"warning":"some capabilities were narrowed"`}
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Cond47() bool {
	return !strings.Contains(__ractx.v10, __ractx.v12)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step49() {
	__ractx.v0.Fatalf("payload does not contain %s: %s", __ractx.v12, __ractx.v10)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Then48() {
	__ractx._ra2d91bb40Step49()
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40If46() {
	if __ractx._ra2d91bb40Cond47() {
		__ractx._ra2d91bb40Then48()
	}
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Loop45() {
	__ractx._ra2d91bb40If46()
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Range43() {
	__ractx._ra2d91bb40RangeValue44()
	for _, __ractx.v12 = range __ractx.t18 {
		if _ra2d91bb40RunLoop(1, func() {
			__ractx._ra2d91bb40Loop45()
		}) {
			return
		}
	}
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Cond51() bool {
	return __ractx.v14 != nil
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40IfInit52() {
	__ractx.v14 = json.
		Unmarshal([]byte(`{"seq":0,"type":"message","time":9,"role":"user","content":"legacy event"}`), &__ractx.v13)
}
