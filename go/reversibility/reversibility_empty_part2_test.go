package reversibility

import (
	"reassay/world"
	"testing"
)

func _ra185d240cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra185d240cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra185d240cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra185d240cLoop)
	if !_ra185d240cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra185d240cLoopMatches(signal _ra185d240cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra185d240cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra185d240cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestUnknownKindIsRefused(t *testing.T) {
	__ractx := &_ra5736bcc6Ctx{v0: t}
	defer func() {
		value := recover()
		_ra5736bcc6RecoverReturn(value)
	}()
	defer func() {
		_ra5736bcc6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra5736bcc6Ctx struct {
	v0     *testing.T
	v1     world.Kind
	v2     Class
	v3     Plan
	defers []func()
}

func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6Step1() {
	__ractx.v1 = world.Kind("fs.future")
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6Cond3() bool {
	return __ractx.v2 != Irreversible
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6IfInit4() {
	__ractx.v2 = ClassOf(__ractx.v1)
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6Step6() {
	__ractx.v0.Fatalf("unknown kind class = %s, want irreversible", __ractx.v2)
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6Then5() {
	__ractx._ra5736bcc6Step6()
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6If2() {
	__ractx._ra5736bcc6IfInit4()
	if __ractx._ra5736bcc6Cond3() {
		__ractx._ra5736bcc6Then5()
	}
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6Step7() {
	__ractx.v3 = Analyze([]world.Op{{Kind: __ractx.v1, Path: "src/future"}})
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6Cond9() bool {
	return __ractx.v3.Class != Irreversible
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6Step11() {
	__ractx.v0.Fatalf("unknown kind plan class = %s, want irreversible", __ractx.v3.Class)
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6Then10() {
	__ractx._ra5736bcc6Step11()
}
