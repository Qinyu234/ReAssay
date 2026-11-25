package bash

import (
	"reassay/world"
	"testing"
)

func (__ractx *_ra378bd6bbCtx) _ra378bd6bbThen19() {
	__ractx._ra378bd6bbStep20()
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbIf17() {
	if __ractx._ra378bd6bbCond18() {
		__ractx._ra378bd6bbThen19()
	}
}
func (__ractx *_ra378bd6bbCtx) execute() {
	__ractx._ra378bd6bbStep1()
	__ractx._ra378bd6bbStep2()
	__ractx._ra378bd6bbStep3()
	__ractx._ra378bd6bbIf4()
	__ractx._ra378bd6bbIf8()
	__ractx._ra378bd6bbStep12()
	__ractx._ra378bd6bbIf13()
	__ractx._ra378bd6bbIf17()
}

var _ra378bd6bbReturn = &struct{}{}

type _ra378bd6bbLoop struct {
	id        int
	breakLoop bool
}

func _ra378bd6bbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra378bd6bbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra378bd6bbReturn {
		panic(value)
	}
}
func _ra378bd6bbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra378bd6bbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra378bd6bbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra378bd6bbLoop)
	if !_ra378bd6bbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra378bd6bbLoopMatches(signal _ra378bd6bbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra378bd6bbAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra378bd6bbAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCdWithoutArgumentReturnsToProjectRoot(t *testing.T) {
	__ractx := &_rad65fe257Ctx{v0: t}
	defer func() {
		value := recover()
		_rad65fe257RecoverReturn(value)
	}()
	defer func() {
		_rad65fe257RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rad65fe257Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     Mount
	v4     error
	v5     string
	v6     string
	v7     int
	defers []func()
}
