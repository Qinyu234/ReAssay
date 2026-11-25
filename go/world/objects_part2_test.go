package world

import (
	"bytes"
	"testing"
)

func (__ractx *_rab78567fbCtx) _rab78567fbIf16() {
	if __ractx._rab78567fbCond17() {
		__ractx._rab78567fbThen18()
	}
}
func (__ractx *_rab78567fbCtx) execute() {
	__ractx._rab78567fbStep1()
	__ractx._rab78567fbIf2()
	__ractx._rab78567fbIf6()
	__ractx._rab78567fbStep11()
	__ractx._rab78567fbIf12()
	__ractx._rab78567fbIf16()
}

var _rab78567fbReturn = &struct{}{}

type _rab78567fbLoop struct {
	id        int
	breakLoop bool
}

func _rab78567fbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab78567fbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab78567fbReturn {
		panic(value)
	}
}
func _rab78567fbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab78567fbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab78567fbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab78567fbLoop)
	if !_rab78567fbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab78567fbLoopMatches(signal _rab78567fbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab78567fbAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab78567fbAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestObjectStoreZstdRoundTrip(t *testing.T) {
	__ractx := &_ra72dd139Ctx{v0: t}
	defer func() {
		value := recover()
		_ra72dd139RecoverReturn(value)
	}()
	defer func() {
		_ra72dd139RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra72dd139Ctx struct {
	v0     *testing.T
	v1     *World
	v2     []byte
	v3     string
	v4     error
	v5     []byte
	v6     []byte
	v7     bool
	defers []func()
}

func (__ractx *_ra72dd139Ctx) _ra72dd139Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2 = bytes.Repeat([]byte("before-image object store reversible bash 0123456789\n"), 512)
}
