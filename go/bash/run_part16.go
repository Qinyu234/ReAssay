package bash

import "reassay/world"

func (__ractx *_ra5dea3cccCtx) _ra5dea3cccSwitch14() {
	__ractx.t13 = __ractx.v9
	__ractx._ra5dea3cccCase21()
}
func (__ractx *_ra5dea3cccCtx) execute() {
	__ractx._ra5dea3cccStep1()
	__ractx._ra5dea3cccIf2()
	__ractx._ra5dea3cccStep10()
	__ractx._ra5dea3cccIf11()
	__ractx._ra5dea3cccSwitch14()
	{
		__ractx.t5, __ractx.t6, __ractx.t7 = lsStep(__ractx.v0, __ractx.v10)
		panic(_ra5dea3cccReturn)
	}
}

var _ra5dea3cccReturn = &struct{}{}

type _ra5dea3cccLoop struct {
	id        int
	breakLoop bool
}

func _ra5dea3cccRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5dea3cccRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5dea3cccReturn {
		panic(value)
	}
}
func _ra5dea3cccRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5dea3cccRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5dea3cccRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5dea3cccLoop)
	if !_ra5dea3cccLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5dea3cccLoopMatches(signal _ra5dea3cccLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5dea3cccAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5dea3cccAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func onePair(pair world.Pair) []world.Pair {
	if pair.Forward.Kind == "" {
		return nil
	}
	return []world.Pair{pair}
}
func writePair(w *world.World, path string, content []byte, appendTo bool) (world.Pair, error) {
	kind := world.KindRedirect
	if appendTo {
		kind = world.KindRedirectAppend
	}
	return applyPair(w, world.Op{Kind: kind, Path: path, Content: content})
}
func checkRedirectParent(w *world.World, path, shown string) (result1 error) {
	__ractx := &_rae5f687b3Ctx{v0: w, v1: path, v2: shown}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_rae5f687b3RecoverReturn(value)
	}()
	defer func() {
		_rae5f687b3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
