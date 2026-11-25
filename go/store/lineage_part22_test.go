package store

import (
	"path/filepath"
	"testing"
)

func _racff9f2f7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_racff9f2f7Loop)
	if !_racff9f2f7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _racff9f2f7LoopMatches(signal _racff9f2f7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _racff9f2f7All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _racff9f2f7Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCompactCostAndReasoningRoundTrip(t *testing.T) {
	__ractx := &_race22dce9Ctx{v0: t}
	defer func() {
		value := recover()
		_race22dce9RecoverReturn(value)
	}()
	defer func() {
		_race22dce9RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _race22dce9Ctx struct {
	v0     *testing.T
	v1     string
	v2     *Store
	v3     *Session
	v4     error
	v5     *Compact
	v6     error
	v7     error
	v8     *Session
	v9     Event
	v10    Event
	v11    string
	v12    error
	v13    string
	v14    []byte
	v15    Event
	v16    error
	v17    []byte
	v18    string
	defers []func()
	t20    []string
	t21    []string
}

func (__ractx *_race22dce9Ctx) _race22dce9Step1() {
	__ractx.v1 = filepath.Join(__ractx.v0.TempDir(), "roundtrip.db")
}
func (__ractx *_race22dce9Ctx) _race22dce9Step2() {
	__ractx.v2 = openAt(__ractx.v0, __ractx.v1)
}
func (__ractx *_race22dce9Ctx) _race22dce9Step3() {
	__ractx.v3, __ractx.v4 = __ractx.v2.Create(`/work/a`, "deepseek", "flash")
}
func (__ractx *_race22dce9Ctx) _race22dce9Cond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_race22dce9Ctx) _race22dce9Step7() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_race22dce9Ctx) _race22dce9Then6() {
	__ractx._race22dce9Step7()
}
func (__ractx *_race22dce9Ctx) _race22dce9If4() {
	if __ractx._race22dce9Cond5() {
		__ractx._race22dce9Then6()
	}
}
func (__ractx *_race22dce9Ctx) _race22dce9Step8() {
	__ractx.v5 = &Compact{FromSeq: 0, ToSeq: 7, KeepLast: 6, Summary: "compacted summary"}
}
func (__ractx *_race22dce9Ctx) _race22dce9Cond10() bool {
	return __ractx.v6 != nil
}
