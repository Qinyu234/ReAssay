package main

import (
	"fmt"
	"os"
	"strings"
)

type _rab81187adLoop struct {
	id        int
	breakLoop bool
}

func _rab81187adRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab81187adRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab81187adReturn {
		panic(value)
	}
}
func _rab81187adRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab81187adRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab81187adRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab81187adLoop)
	if !_rab81187adLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab81187adLoopMatches(signal _rab81187adLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab81187adAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab81187adAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func fail(message string) {
	fmt.Fprintln(os.Stderr, "modelserver: "+strings.TrimSpace(message))
	os.Exit(1)
}
