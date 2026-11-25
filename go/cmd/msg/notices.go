package main

import (
	"fmt"
	"reassay/world"
)

func notices(tail world.Record, ok bool, lastFs int64, interrupt world.Interrupt, interrupted bool) []string {
	var out []string
	if text := rollbackNotice(tail, ok, lastFs); text != "" {
		out = append(out, text)
	}
	if text := interruptNotice(interrupt, interrupted); text != "" {
		out = append(out, text)
	}
	return out
}
func rollbackNotice(tail world.Record, ok bool, lastFs int64) (result1 string) {
	__ractx := &_ra501b10baCtx{v0: tail, v1: ok, v2: lastFs}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra501b10baRecoverReturn(value)
	}()
	defer func() {
		_ra501b10baRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra501b10baCtx struct {
	v0     world.Record
	v1     bool
	v2     int64
	t3     string
	defers []func()
}

func (__ractx *_ra501b10baCtx) _ra501b10baCond2() bool {
	return _raAny(func() bool {
		return !__ractx.v1
	}, func() bool {
		return __ractx.v0.Kind != world.KindUndo
	}, func() bool {
		return __ractx.v0.Seq <= __ractx.v2
	})
}
func (__ractx *_ra501b10baCtx) _ra501b10baThen3() {
	{
		__ractx.t3 = ""
		panic(_ra501b10baReturn)
	}
}
func (__ractx *_ra501b10baCtx) _ra501b10baIf1() {
	if __ractx._ra501b10baCond2() {
		__ractx._ra501b10baThen3()
	}
}
func (__ractx *_ra501b10baCtx) execute() {
	__ractx._ra501b10baIf1()
	{
		__ractx.t3 = fmt.Sprintf("the world was rolled back after this session (chain tail #%d"+
			" is an undo); do not assume the previous change is still the"+"re.", __ractx.v0.Seq)
		panic(_ra501b10baReturn)
	}
}

var _ra501b10baReturn = &struct{}{}

type _ra501b10baLoop struct {
	id        int
	breakLoop bool
}

func _ra501b10baRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra501b10baRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra501b10baReturn {
		panic(value)
	}
}
func _ra501b10baRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra501b10baRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra501b10baRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra501b10baLoop)
	if !_ra501b10baLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra501b10baLoopMatches(signal _ra501b10baLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
