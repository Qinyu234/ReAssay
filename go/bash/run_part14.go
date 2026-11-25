package bash

import "reassay/world"

func (__ractx *_ra7d67df8Ctx) execute() {
	__ractx._ra7d67df8Step1()
	__ractx._ra7d67df8Step2()
	__ractx._ra7d67df8Switch3()
	{
		__ractx.t5, __ractx.t6 = &__ractx.v7, nil
		panic(_ra7d67df8Return)
	}
}

var _ra7d67df8Return = &struct{}{}

type _ra7d67df8Loop struct {
	id        int
	breakLoop bool
}

func _ra7d67df8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7d67df8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7d67df8Return {
		panic(value)
	}
}
func _ra7d67df8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7d67df8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7d67df8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7d67df8Loop)
	if !_ra7d67df8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7d67df8LoopMatches(signal _ra7d67df8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7d67df8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7d67df8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func lsStepMounted(w *world.World, s *step, cwd string,
	mount Mount, shown string) (result1 string, result2 []world.Pair, result3 error) {
	__ractx := &_ra5dea3cccCtx{v0: w, v1: s, v2: cwd, v3: mount, v4: shown}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		result2 = __ractx.t6
		result3 = __ractx.t7
		_ra5dea3cccRecoverReturn(value)
	}()
	defer func() {
		_ra5dea3cccRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5dea3cccCtx struct {
	v0     *world.World
	v1     *step
	v2     string
	v3     Mount
	v4     string
	t5     string
	t6     []world.Pair
	t7     error
	v8     string
	v9     Layer
	v10    string
	v11    bool
	defers []func()
	t13    Layer
}

func (__ractx *_ra5dea3cccCtx) _ra5dea3cccStep1() {
	__ractx.v8 = __ractx.v1.path
}
