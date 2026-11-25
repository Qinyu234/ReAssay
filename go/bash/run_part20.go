package bash

import "reassay/world"

type _ra5da43a99Loop struct {
	id        int
	breakLoop bool
}

func _ra5da43a99RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5da43a99RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5da43a99Return {
		panic(value)
	}
}
func _ra5da43a99RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5da43a99RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5da43a99RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5da43a99Loop)
	if !_ra5da43a99LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5da43a99LoopMatches(signal _ra5da43a99Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5da43a99All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5da43a99Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func sedPairs(w *world.World, path string, scripts []string) (result1 []world.Pair, result2 error) {
	__ractx := &_raf8168132Ctx{v0: w, v1: path, v2: scripts}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_raf8168132RecoverReturn(value)
	}()
	defer func() {
		_raf8168132RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf8168132Ctx struct {
	v0     *world.World
	v1     string
	v2     []string
	t3     []world.Pair
	t4     error
	v5     []world.Pair
	v6     string
	v7     sedOp
	v8     error
	v9     []byte
	v10    world.Doc
	v11    world.Op
	v12    world.Pair
	v13    error
	defers []func()
	t15    []string
	t16    []world.Op
}

func (__ractx *_raf8168132Ctx) _raf8168132RangeValue2() {
	__ractx.t15 = __ractx.v2
}
func (__ractx *_raf8168132Ctx) _raf8168132Step4() {
	__ractx.v7, __ractx.v8 = parseSed(__ractx.v6)
}
func (__ractx *_raf8168132Ctx) _raf8168132Cond6() bool {
	return __ractx.v8 != nil
}
