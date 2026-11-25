package main

import (
	"fmt"
	"os"
)

func _ra5e70127dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5e70127dLoop)
	if !_ra5e70127dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5e70127dLoopMatches(signal _ra5e70127dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5e70127dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5e70127dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func fail(msg string) {
	fmt.Fprintln(os.Stderr, "msg: "+msg)
	os.Exit(1)
}
