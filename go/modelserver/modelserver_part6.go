package modelserver

import (
	"encoding/json"
	"fmt"
	"strings"
)

func _ra8a4ccd8eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8a4ccd8eLoop)
	if !_ra8a4ccd8eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8a4ccd8eLoopMatches(signal _ra8a4ccd8eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8a4ccd8eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8a4ccd8eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func decodeLedger(raw string) (result1 []UsageLine, result2 error) {
	__ractx := &_raf29cfd60Ctx{v0: raw}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_raf29cfd60RecoverReturn(value)
	}()
	defer func() {
		_raf29cfd60RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf29cfd60Ctx struct {
	v0     string
	t1     []UsageLine
	t2     error
	v3     []UsageLine
	v4     string
	v5     UsageLine
	v6     error
	defers []func()
	t8     []string
}

func (__ractx *_raf29cfd60Ctx) _raf29cfd60RangeValue2() {
	__ractx.t8 = strings.Split(__ractx.v0, "\n")
}
func (__ractx *_raf29cfd60Ctx) _raf29cfd60Step4() {
	__ractx.v4 = strings.TrimSpace(__ractx.v4)
}
func (__ractx *_raf29cfd60Ctx) _raf29cfd60Cond6() bool {
	return __ractx.v4 == ""
}
func (__ractx *_raf29cfd60Ctx) _raf29cfd60Then7() {
	panic(_raf29cfd60Loop{id: 1, breakLoop: false})
}
func (__ractx *_raf29cfd60Ctx) _raf29cfd60If5() {
	if __ractx._raf29cfd60Cond6() {
		__ractx._raf29cfd60Then7()
	}
}
func (__ractx *_raf29cfd60Ctx) _raf29cfd60Cond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raf29cfd60Ctx) _raf29cfd60IfInit10() {
	__ractx.v6 = json.Unmarshal([]byte(__ractx.v4), &__ractx.v5)
}
func (__ractx *_raf29cfd60Ctx) _raf29cfd60Then11() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("modelserver: decode usage ledger: %w", __ractx.v6)
		panic(_raf29cfd60Return)
	}
}
func (__ractx *_raf29cfd60Ctx) _raf29cfd60If8() {
	__ractx._raf29cfd60IfInit10()
	if __ractx._raf29cfd60Cond9() {
		__ractx._raf29cfd60Then11()
	}
}
func (__ractx *_raf29cfd60Ctx) _raf29cfd60Step12() {
	__ractx.v3 = append(__ractx.v3, __ractx.v5)
}
