package store

import (
	"encoding/json"
	"strings"
)

func (__ractx *_race22dce9Ctx) _race22dce9Cond56() bool {
	return !strings.Contains(__ractx.v11, __ractx.v13)
}
func (__ractx *_race22dce9Ctx) _race22dce9Step58() {
	__ractx.v0.Fatalf("payload does not contain %s: %s", __ractx.v13, __ractx.v11)
}
func (__ractx *_race22dce9Ctx) _race22dce9Then57() {
	__ractx._race22dce9Step58()
}
func (__ractx *_race22dce9Ctx) _race22dce9If55() {
	if __ractx._race22dce9Cond56() {
		__ractx._race22dce9Then57()
	}
}
func (__ractx *_race22dce9Ctx) _race22dce9Loop54() {
	__ractx._race22dce9If55()
}
func (__ractx *_race22dce9Ctx) _race22dce9Range52() {
	__ractx._race22dce9RangeValue53()
	for _, __ractx.v13 = range __ractx.t20 {
		if _race22dce9RunLoop(1, func() {
			__ractx._race22dce9Loop54()
		}) {
			return
		}
	}
}
func (__ractx *_race22dce9Ctx) _race22dce9Step59() {
	__ractx.v14 = []byte("{\"seq\":1,\"type\":\"message\",\"time\":5,\"role\":\"assistant\",\"conte" +
		"nt\":\"legacy\",\"output\":9}")
}
func (__ractx *_race22dce9Ctx) _race22dce9Cond61() bool {
	return __ractx.v16 != nil
}
func (__ractx *_race22dce9Ctx) _race22dce9IfInit62() {
	__ractx.v16 = json.Unmarshal(__ractx.v14, &__ractx.v15)
}
func (__ractx *_race22dce9Ctx) _race22dce9Step64() {
	__ractx.v0.Fatalf("legacy event JSON cannot be decoded: %v", __ractx.v16)
}
func (__ractx *_race22dce9Ctx) _race22dce9Then63() {
	__ractx._race22dce9Step64()
}
func (__ractx *_race22dce9Ctx) _race22dce9If60() {
	__ractx._race22dce9IfInit62()
	if __ractx._race22dce9Cond61() {
		__ractx._race22dce9Then63()
	}
}
func (__ractx *_race22dce9Ctx) _race22dce9Cond66() bool {
	return _raAny(func() bool {
		return __ractx.v15.Reasoning != 0
	}, func() bool {
		return __ractx.v15.CostUSD !=
			0
	}, func() bool {
		return __ractx.v15.PriceVersion != ""
	}, func() bool {
		return __ractx.v15.Compact !=
			nil
	}, func() bool {
		return __ractx.v15.Content != "legacy"
	}, func() bool {
		return __ractx.v15.Output != 9
	})
}
func (__ractx *_race22dce9Ctx) _race22dce9Step68() {
	__ractx.v0.Fatalf("a legacy event decoded new fields: %+v", __ractx.v15)
}
func (__ractx *_race22dce9Ctx) _race22dce9Then67() {
	__ractx._race22dce9Step68()
}
func (__ractx *_race22dce9Ctx) _race22dce9If65() {
	if __ractx._race22dce9Cond66() {
		__ractx._race22dce9Then67()
	}
}
func (__ractx *_race22dce9Ctx) _race22dce9Step69() {
	__ractx.v17, __ractx.v4 = json.Marshal(Event{Type: "message", Role: "user", Content: "ask"})
}
func (__ractx *_race22dce9Ctx) _race22dce9Cond71() bool {
	return __ractx.v4 != nil
}
func (__ractx *_race22dce9Ctx) _race22dce9Step73() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_race22dce9Ctx) _race22dce9Then72() {
	__ractx._race22dce9Step73()
}
func (__ractx *_race22dce9Ctx) _race22dce9If70() {
	if __ractx._race22dce9Cond71() {
		__ractx._race22dce9Then72()
	}
}
