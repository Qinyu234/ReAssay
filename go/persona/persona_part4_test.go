package persona

import "testing"

func (__ractx *_ra8443b876Ctx) execute() {
	__ractx._ra8443b876Step1()
	__ractx._ra8443b876Step2()
	__ractx._ra8443b876If3()
	__ractx._ra8443b876Range7()
	__ractx._ra8443b876Step18()
	__ractx._ra8443b876If19()
	__ractx._ra8443b876Step23()
	__ractx._ra8443b876Range24()
	__ractx._ra8443b876If28()
	__ractx._ra8443b876If32()
	__ractx._ra8443b876Step36()
	__ractx._ra8443b876If37()
	__ractx._ra8443b876If41()
	__ractx._ra8443b876Step45()
	__ractx._ra8443b876If46()
	__ractx._ra8443b876If50()
}

var _ra8443b876Return = &struct{}{}

type _ra8443b876Loop struct {
	id        int
	breakLoop bool
}

func _ra8443b876RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8443b876RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8443b876Return {
		panic(value)
	}
}
func _ra8443b876RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8443b876RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8443b876RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8443b876Loop)
	if !_ra8443b876LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8443b876LoopMatches(signal _ra8443b876Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8443b876All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8443b876Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestPublishRevisionsAreImmutable(t *testing.T) {
	__ractx := &_ra9335b1afCtx{v0: t}
	defer func() {
		value := recover()
		_ra9335b1afRecoverReturn(value)
	}()
	defer func() {
		_ra9335b1afRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra9335b1afCtx struct {
	v0     *testing.T
	v1     *Catalog
	v2     Skill
	v3     error
	v4     Skill
	v5     Skill
	v6     Skill
	v7     Skill
	v8     error
	v9     error
	v10    error
	defers []func()
}
