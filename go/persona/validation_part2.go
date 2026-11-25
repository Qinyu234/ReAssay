package persona

import "fmt"

func (__ractx *_rabfad6c03Ctx) execute() {
	__ractx._rabfad6c03If1()
	__ractx._rabfad6c03If4()
	__ractx._rabfad6c03If7()
	__ractx._rabfad6c03Range10()
	{
		__ractx.t1 = nil
		panic(_rabfad6c03Return)
	}
}

var _rabfad6c03Return = &struct{}{}

type _rabfad6c03Loop struct {
	id        int
	breakLoop bool
}

func _rabfad6c03RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabfad6c03RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabfad6c03Return {
		panic(value)
	}
}
func _rabfad6c03RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabfad6c03RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabfad6c03RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabfad6c03Loop)
	if !_rabfad6c03LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabfad6c03LoopMatches(signal _rabfad6c03Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabfad6c03All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabfad6c03Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func validatePersona(value Persona) (result1 error) {
	__ractx := &_ra2603720eCtx{v0: value}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra2603720eRecoverReturn(value)
	}()
	defer func() {
		_ra2603720eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra2603720eCtx struct {
	v0     Persona
	t1     error
	v2     SkillRef
	defers []func()
	t4     []SkillRef
}

func (__ractx *_ra2603720eCtx) _ra2603720eCond2() bool {
	return !validID(__ractx.v0.ID)
}
func (__ractx *_ra2603720eCtx) _ra2603720eThen3() {
	{
		__ractx.t1 = fmt.Errorf("%w: persona id %q", ErrInvalid, __ractx.v0.ID)
		panic(_ra2603720eReturn)
	}
}
