package store

import (
	"path/filepath"
	"testing"
)

func _race22dce9RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_race22dce9Loop)
	if !_race22dce9LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _race22dce9LoopMatches(signal _race22dce9Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _race22dce9All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _race22dce9Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestAuditFieldsRoundTrip(t *testing.T) {
	__ractx := &_ra2d91bb40Ctx{v0: t}
	defer func() {
		value := recover()
		_ra2d91bb40RecoverReturn(value)
	}()
	defer func() {
		_ra2d91bb40RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2d91bb40Ctx struct {
	v0     *testing.T
	v1     string
	v2     *Store
	v3     *Session
	v4     error
	v5     *Session
	v6     error
	v7     error
	v8     *Session
	v9     Event
	v10    string
	v11    error
	v12    string
	v13    Event
	v14    error
	v15    []byte
	v16    string
	defers []func()
	t18    []string
	t19    []string
}

func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step1() {
	__ractx.v1 = filepath.Join(__ractx.v0.TempDir(), "audit.db")
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step2() {
	__ractx.v2 = openAt(__ractx.v0, __ractx.v1)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step3() {
	__ractx.v3, __ractx.v4 = __ractx.v2.Create(`/work/audit`, "deepseek", "flash")
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Cond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step7() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Then6() {
	__ractx._ra2d91bb40Step7()
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40If4() {
	if __ractx._ra2d91bb40Cond5() {
		__ractx._ra2d91bb40Then6()
	}
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step8() {
	__ractx.v5, __ractx.v4 = __ractx.v2.CreateChild(`/work/audit`, "deepseek", "flash", __ractx.v3.ID(), 1)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Cond10() bool {
	return __ractx.v4 != nil
}
