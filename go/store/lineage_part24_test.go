package store

import "reflect"

func (__ractx *_race22dce9Ctx) _race22dce9Step33() {
	__ractx.v0.Fatalf("reasoning/cost fields lost: %+v", __ractx.v9)
}
func (__ractx *_race22dce9Ctx) _race22dce9Then32() {
	__ractx._race22dce9Step33()
}
func (__ractx *_race22dce9Ctx) _race22dce9If30() {
	if __ractx._race22dce9Cond31() {
		__ractx._race22dce9Then32()
	}
}
func (__ractx *_race22dce9Ctx) _race22dce9Cond35() bool {
	return __ractx.v9.Compact != nil
}
func (__ractx *_race22dce9Ctx) _race22dce9Step37() {
	__ractx.v0.Fatalf("a plain message carried compact: %+v", __ractx.v9.Compact)
}
func (__ractx *_race22dce9Ctx) _race22dce9Then36() {
	__ractx._race22dce9Step37()
}
func (__ractx *_race22dce9Ctx) _race22dce9If34() {
	if __ractx._race22dce9Cond35() {
		__ractx._race22dce9Then36()
	}
}
func (__ractx *_race22dce9Ctx) _race22dce9Step38() {
	__ractx.v10 = __ractx.v8.Events[1]
}
func (__ractx *_race22dce9Ctx) _race22dce9Cond40() bool {
	return __ractx.v10.Compact == nil || !reflect.DeepEqual(*__ractx.v10.Compact, *__ractx.v5)
}
func (__ractx *_race22dce9Ctx) _race22dce9Step42() {
	__ractx.v0.Fatalf("compact fields lost: %+v", __ractx.v10.Compact)
}
func (__ractx *_race22dce9Ctx) _race22dce9Then41() {
	__ractx._race22dce9Step42()
}
func (__ractx *_race22dce9Ctx) _race22dce9If39() {
	if __ractx._race22dce9Cond40() {
		__ractx._race22dce9Then41()
	}
}
func (__ractx *_race22dce9Ctx) _race22dce9Cond44() bool {
	return _raAny(func() bool {
		return __ractx.v10.Reasoning != 3
	}, func() bool {
		return __ractx.v10.CostUSD != 0.5
	}, func() bool {
		return __ractx.v10.PriceVersion != "2025-11"
	})
}
func (__ractx *_race22dce9Ctx) _race22dce9Step46() {
	__ractx.v0.Fatalf("compact event cost fields lost: %+v", __ractx.v10)
}
func (__ractx *_race22dce9Ctx) _race22dce9Then45() {
	__ractx._race22dce9Step46()
}
func (__ractx *_race22dce9Ctx) _race22dce9If43() {
	if __ractx._race22dce9Cond44() {
		__ractx._race22dce9Then45()
	}
}
func (__ractx *_race22dce9Ctx) _race22dce9Cond48() bool {
	return __ractx.v12 != nil
}
func (__ractx *_race22dce9Ctx) _race22dce9IfInit49() {
	__ractx.v12 = __ractx.v2.db.QueryRow(__ractx.v2.
		q("select payload from events where session_id = ? and seq = 1"), __ractx.v3.ID()).Scan(&__ractx.v11)
}
func (__ractx *_race22dce9Ctx) _race22dce9Step51() {
	__ractx.v0.Fatal(__ractx.v12)
}
func (__ractx *_race22dce9Ctx) _race22dce9Then50() {
	__ractx._race22dce9Step51()
}
func (__ractx *_race22dce9Ctx) _race22dce9If47() {
	__ractx._race22dce9IfInit49()
	if __ractx._race22dce9Cond48() {
		__ractx._race22dce9Then50()
	}
}
func (__ractx *_race22dce9Ctx) _race22dce9RangeValue53() {
	__ractx.t20 = []string{`"compact"`, `"reasoning":3`, `"cost_usd":0.5`, `"price_version":"2025-11"`}
}
