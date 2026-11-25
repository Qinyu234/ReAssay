package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func (__ractx *_ra2b8db7efCtx) execute() {
	__ractx._ra2b8db7efStep1()
	__ractx._ra2b8db7efStep2()
	__ractx._ra2b8db7efIf3()
	__ractx._ra2b8db7efIf7()
	__ractx._ra2b8db7efIf11()
}

var _ra2b8db7efReturn = &struct{}{}

type _ra2b8db7efLoop struct {
	id        int
	breakLoop bool
}

func _ra2b8db7efRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2b8db7efRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2b8db7efReturn {
		panic(value)
	}
}
func _ra2b8db7efRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2b8db7efRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2b8db7efRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2b8db7efLoop)
	if !_ra2b8db7efLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2b8db7efLoopMatches(signal _ra2b8db7efLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2b8db7efAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2b8db7efAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestBashCatMissingRecordsNothing(t *testing.T) {
	__ractx := &_rad2595819Ctx{v0: t}
	defer func() {
		value := recover()
		_rad2595819RecoverReturn(value)
	}()
	defer func() {
		_rad2595819RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rad2595819Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.Chain
	v3     int
	v4     Reply
	v5     int
	defers []func()
}

func (__ractx *_rad2595819Ctx) _rad2595819Step1() {
	__ractx.v1, _, __ractx.v2 = newManager(__ractx.v0, nil)
}
func (__ractx *_rad2595819Ctx) _rad2595819Step2() {
	__ractx.v3 = chainLen(__ractx.v0, __ractx.v2)
}
func (__ractx *_rad2595819Ctx) _rad2595819Step3() {
	__ractx.v4 = __ractx.v1.Run(context.Background(), "cat missing.txt", "")
}
func (__ractx *_rad2595819Ctx) _rad2595819Cond5() bool {
	return __ractx.v4.Exit == 0 || __ractx.v4.Err == nil
}
