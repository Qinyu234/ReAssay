package persona

import (
	"errors"
	"testing"
)

var _ra2b2a2c15Return = &struct{}{}

type _ra2b2a2c15Loop struct {
	id        int
	breakLoop bool
}

func _ra2b2a2c15RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2b2a2c15RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2b2a2c15Return {
		panic(value)
	}
}
func _ra2b2a2c15RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2b2a2c15RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2b2a2c15RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2b2a2c15Loop)
	if !_ra2b2a2c15LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2b2a2c15LoopMatches(signal _ra2b2a2c15Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2b2a2c15All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2b2a2c15Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestPublishPersonaValidatesSkillRefs(t *testing.T) {
	__ractx := &_ra7cdb6079Ctx{v0: t}
	defer func() {
		value := recover()
		_ra7cdb6079RecoverReturn(value)
	}()
	defer func() {
		_ra7cdb6079RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7cdb6079Ctx struct {
	v0     *testing.T
	v1     *Catalog
	v2     error
	v3     error
	v4     error
	v5     Persona
	v6     error
	v7     Resolved
	v8     Persona
	v9     error
	defers []func()
}

func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Step1() {
	__ractx.v1, _ = openCatalog(__ractx.v0)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Cond3() bool {
	return !errors.Is(__ractx.v2, ErrInvalid)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079IfInit4() {
	_, __ractx.v2 = __ractx.v1.PublishPersona(Persona{ID: "bad",
		Name: "bad", Prompt: "bad.", Skills: []SkillRef{{ID: "missing", Revision: 0}}}, 0)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Step6() {
	__ractx.v0.Fatalf("a missing skill should return ErrInvalid, got %v", __ractx.v2)
}
