package persona

import "testing"

func (__ractx *_ra65052e54Ctx) _ra65052e54If27() {
	if __ractx._ra65052e54Cond28() {
		__ractx._ra65052e54Then29()
	}
}
func (__ractx *_ra65052e54Ctx) execute() {
	__ractx._ra65052e54Step1()
	__ractx._ra65052e54Step2()
	__ractx._ra65052e54If3()
	__ractx._ra65052e54Step7()
	__ractx._ra65052e54If8()
	__ractx._ra65052e54If12()
	__ractx._ra65052e54If17()
	__ractx._ra65052e54Step22()
	__ractx._ra65052e54If23()
	__ractx._ra65052e54If27()
}

var _ra65052e54Return = &struct{}{}

type _ra65052e54Loop struct {
	id        int
	breakLoop bool
}

func _ra65052e54RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra65052e54RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra65052e54Return {
		panic(value)
	}
}
func _ra65052e54RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra65052e54RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra65052e54RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra65052e54Loop)
	if !_ra65052e54LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra65052e54LoopMatches(signal _ra65052e54Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra65052e54All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra65052e54Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestReloadSeesDirectFileEdit(t *testing.T) {
	__ractx := &_ra79b106a1Ctx{v0: t}
	defer func() {
		value := recover()
		_ra79b106a1RecoverReturn(value)
	}()
	defer func() {
		_ra79b106a1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra79b106a1Ctx struct {
	v0     *testing.T
	v1     *Catalog
	v2     string
	v3     Persona
	v4     storedCatalog
	v5     []byte
	v6     error
	v7     error
	v8     error
	v9     Persona
	v10    error
	defers []func()
}
