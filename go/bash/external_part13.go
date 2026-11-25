package bash

import (
	"context"
	"reassay/world"
)

func (__ractx *_ra894a20f2Ctx) execute() {
	__ractx._ra894a20f2Step1()
	__ractx._ra894a20f2If2()
	__ractx._ra894a20f2Step7()
	__ractx._ra894a20f2If8()
	__ractx._ra894a20f2Range12()
	__ractx._ra894a20f2Step20()
	__ractx._ra894a20f2Range21()
	__ractx._ra894a20f2Range33()
	{
		__ractx.t2 = __ractx.v10
		panic(_ra894a20f2Return)
	}
}

var _ra894a20f2Return = &struct{}{}

type _ra894a20f2Loop struct {
	id        int
	breakLoop bool
}

func _ra894a20f2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra894a20f2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra894a20f2Return {
		panic(value)
	}
}
func _ra894a20f2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra894a20f2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra894a20f2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra894a20f2Loop)
	if !_ra894a20f2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra894a20f2LoopMatches(signal _ra894a20f2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra894a20f2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra894a20f2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func runExternal(ctx context.Context, w *world.World, cwd string,
	mount Mount, args, env []string) (result1 string, result2 int, result3 []world.Pair, result4 error) {
	__ractx := &_ra14adc20aCtx{v0: ctx, v1: w, v2: cwd, v3: mount, v4: args, v5: env}
	defer func() {
		value := recover()
		result1 = __ractx.t6
		result2 = __ractx.t7
		result3 = __ractx.t8
		result4 = __ractx.t9
		_ra14adc20aRecoverReturn(value)
	}()
	defer func() {
		_ra14adc20aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
