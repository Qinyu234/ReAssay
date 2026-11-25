package world

import (
	"errors"
	"io/fs"
	"testing"
)

func (__ractx *_rabd2cc9ccCtx) _rabd2cc9ccIf11() {
	__ractx._rabd2cc9ccIfInit13()
	if __ractx._rabd2cc9ccCond12() {
		__ractx._rabd2cc9ccThen14()
	}
}
func (__ractx *_rabd2cc9ccCtx) execute() {
	__ractx._rabd2cc9ccStep1()
	__ractx._rabd2cc9ccIf2()
	__ractx._rabd2cc9ccIf6()
	__ractx._rabd2cc9ccIf11()
}

var _rabd2cc9ccReturn = &struct{}{}

type _rabd2cc9ccLoop struct {
	id        int
	breakLoop bool
}

func _rabd2cc9ccRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabd2cc9ccRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabd2cc9ccReturn {
		panic(value)
	}
}
func _rabd2cc9ccRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabd2cc9ccRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabd2cc9ccRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabd2cc9ccLoop)
	if !_rabd2cc9ccLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabd2cc9ccLoopMatches(signal _rabd2cc9ccLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabd2cc9ccAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabd2cc9ccAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestResolveMissingParentReportsNotExist(t *testing.T) {
	w := tempWorld(t)
	if _, err := w.resolve("a/b.txt", false); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("resolve = %v, want fs.ErrNotExist", err)
	}
	if _, err := w.resolve("a", false); err != nil {
		t.Fatalf("the last component should not error: %v", err)
	}
}
