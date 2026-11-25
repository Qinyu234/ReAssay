package store

import (
	"path/filepath"
	"testing"
)

func _ra711bba47RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra711bba47RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra711bba47RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra711bba47Loop)
	if !_ra711bba47LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra711bba47LoopMatches(signal _ra711bba47Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra711bba47All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra711bba47Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestReopenKeepsAllFields(t *testing.T) {
	__ractx := &_raa2f3e417Ctx{v0: t}
	defer func() {
		value := recover()
		_raa2f3e417RecoverReturn(value)
	}()
	defer func() {
		_raa2f3e417RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa2f3e417Ctx struct {
	v0     *testing.T
	v1     string
	v2     *Store
	v3     *Session
	v4     error
	v5     []Event
	v6     error
	v7     error
	v8     *Store
	v9     *Session
	v10    int
	defers []func()
	t12    []Event
}

func (__ractx *_raa2f3e417Ctx) _raa2f3e417Step1() {
	__ractx.v1 = filepath.Join(__ractx.v0.TempDir(), "roundtrip.db")
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Step2() {
	__ractx.v2 = openAt(__ractx.v0, __ractx.v1)
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Step3() {
	__ractx.v3, __ractx.v4 = __ractx.v2.Resume(`/work/a`, "deepseek", "flash")
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Cond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Step7() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Then6() {
	__ractx._raa2f3e417Step7()
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417If4() {
	if __ractx._raa2f3e417Cond5() {
		__ractx._raa2f3e417Then6()
	}
}
