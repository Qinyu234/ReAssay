package persona

import (
	"errors"
	"testing"
)

func _ra983c2bb6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra983c2bb6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra983c2bb6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra983c2bb6Loop)
	if !_ra983c2bb6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra983c2bb6LoopMatches(signal _ra983c2bb6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra983c2bb6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra983c2bb6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestUnknownAndInvalid(t *testing.T) {
	__ractx := &_ra83c7bf8aCtx{v0: t}
	defer func() {
		value := recover()
		_ra83c7bf8aRecoverReturn(value)
	}()
	defer func() {
		_ra83c7bf8aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra83c7bf8aCtx struct {
	v0     *testing.T
	v1     *Catalog
	v2     error
	v3     error
	v4     error
	v5     error
	v6     error
	v7     error
	v8     error
	v9     error
	defers []func()
}

func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aStep1() {
	__ractx.v1, _ = openCatalog(__ractx.v0)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aCond3() bool {
	return !errors.Is(__ractx.v2, ErrNotFound)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aIfInit4() {
	_, __ractx.v2 = __ractx.v1.Persona("missing", 0)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aStep6() {
	__ractx.v0.Fatalf("unknown persona = %v", __ractx.v2)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aThen5() {
	__ractx._ra83c7bf8aStep6()
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aIf2() {
	__ractx._ra83c7bf8aIfInit4()
	if __ractx._ra83c7bf8aCond3() {
		__ractx._ra83c7bf8aThen5()
	}
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aCond8() bool {
	return !errors.Is(__ractx.v3, ErrNotFound)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aIfInit9() {
	_, __ractx.v3 = __ractx.v1.Skill("missing", 0)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aStep11() {
	__ractx.v0.Fatalf("unknown skill = %v", __ractx.v3)
}
