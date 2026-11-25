package modelserver

import "reassay/configuration"

func _ra5309f6faRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5309f6faReturn {
		panic(value)
	}
}
func _ra5309f6faRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5309f6faRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5309f6faRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5309f6faLoop)
	if !_ra5309f6faLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5309f6faLoopMatches(signal _ra5309f6faLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5309f6faAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5309f6faAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func personaComponent(kind string) bool {
	return kind == "persona" || kind == "skill"
}
func hasToolComponent(revision configuration.Revision, id string) (result1 bool) {
	__ractx := &_ra91bbc302Ctx{v0: revision, v1: id}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra91bbc302RecoverReturn(value)
	}()
	defer func() {
		_ra91bbc302RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra91bbc302Ctx struct {
	v0     configuration.Revision
	v1     string
	t2     bool
	v3     configuration.Component
	defers []func()
	t5     []configuration.Component
}

func (__ractx *_ra91bbc302Ctx) _ra91bbc302RangeValue2() {
	__ractx.t5 = __ractx.v0.Components
}
func (__ractx *_ra91bbc302Ctx) _ra91bbc302Cond5() bool {
	return __ractx.v3.Kind == "tool" && __ractx.v3.ID == __ractx.v1
}
func (__ractx *_ra91bbc302Ctx) _ra91bbc302Then6() {
	{
		__ractx.t2 = true
		panic(_ra91bbc302Return)
	}
}
func (__ractx *_ra91bbc302Ctx) _ra91bbc302If4() {
	if __ractx._ra91bbc302Cond5() {
		__ractx._ra91bbc302Then6()
	}
}
func (__ractx *_ra91bbc302Ctx) _ra91bbc302Loop3() {
	__ractx._ra91bbc302If4()
}
