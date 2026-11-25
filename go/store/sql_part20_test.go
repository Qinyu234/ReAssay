package store

import "reflect"

func (__ractx *_raa2f3e417Ctx) _raa2f3e417If21() {
	if __ractx._raa2f3e417Cond22() {
		__ractx._raa2f3e417Then23()
	}
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Cond26() bool {
	return _raAny(func() bool {
		return __ractx.v9.Header.ID != __ractx.v3.ID()
	}, func() bool {
		return __ractx.v9.Header.Provider != "deepseek"
	}, func() bool {
		return __ractx.v9.Header.Model !=
			"flash"
	}, func() bool {
		return __ractx.v9.Header.Cwd != `/work/a`
	}, func() bool {
		return __ractx.v9.Header.CreatedAt == 0
	})
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Step28() {
	__ractx.v0.Fatalf("session header lost: %+v", __ractx.v9.Header)
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Then27() {
	__ractx._raa2f3e417Step28()
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417If25() {
	if __ractx._raa2f3e417Cond26() {
		__ractx._raa2f3e417Then27()
	}
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Cond30() bool {
	return len(__ractx.v9.Events) != len(__ractx.v5)
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Step32() {
	__ractx.v0.Fatalf("read %d records, want %d", len(__ractx.v9.Events), len(__ractx.v5))
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Then31() {
	__ractx._raa2f3e417Step32()
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417If29() {
	if __ractx._raa2f3e417Cond30() {
		__ractx._raa2f3e417Then31()
	}
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417RangeValue34() {
	__ractx.t12 = __ractx.v5
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Step36() {
	__ractx.v5[__ractx.v10].Seq = int64(__ractx.v10)
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Cond38() bool {
	return __ractx.v9.Events[__ractx.v10].Time == 0
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Step40() {
	__ractx.v0.Fatalf("time is not set on record %d", __ractx.v10)
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Then39() {
	__ractx._raa2f3e417Step40()
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417If37() {
	if __ractx._raa2f3e417Cond38() {
		__ractx._raa2f3e417Then39()
	}
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Step41() {
	__ractx.v9.Events[__ractx.v10].Time = 0
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Cond43() bool {
	return !reflect.DeepEqual(__ractx.v9.Events[__ractx.v10], __ractx.v5[__ractx.v10])
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Step45() {
	__ractx.v0.Fatalf("record %d lost fields:\n got %+v\nwant %+v",
		__ractx.v10, __ractx.v9.Events[__ractx.v10], __ractx.v5[__ractx.v10])
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Then44() {
	__ractx._raa2f3e417Step45()
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417If42() {
	if __ractx._raa2f3e417Cond43() {
		__ractx._raa2f3e417Then44()
	}
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Loop35() {
	__ractx._raa2f3e417Step36()
	__ractx._raa2f3e417If37()
	__ractx._raa2f3e417Step41()
	__ractx._raa2f3e417If42()
}
