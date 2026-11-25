package main

import (
	"fmt"
	"os"
	"strings"
)

func (__ractx *_ra83dc464dCtx) _ra83dc464dThen16() {
	{
		__ractx.t1, __ractx.t2 = "",
			fmt.Errorf("failed to read modelserver token %s: %w; set $REASSAY_MODEL_"+
				"TOKEN or point -model-token-file at it", __ractx.v6, __ractx.v8)
		panic(_ra83dc464dReturn)
	}
}
func (__ractx *_ra83dc464dCtx) _ra83dc464dIf14() {
	if __ractx._ra83dc464dCond15() {
		__ractx._ra83dc464dThen16()
	}
}
func (__ractx *_ra83dc464dCtx) execute() {
	__ractx._ra83dc464dIf1()
	__ractx._ra83dc464dIf8()
	__ractx._ra83dc464dStep12()
	__ractx._ra83dc464dStep13()
	__ractx._ra83dc464dIf14()
	{
		__ractx.t1, __ractx.t2 = strings.TrimSpace(string(__ractx.v7)), nil
		panic(_ra83dc464dReturn)
	}
}

var _ra83dc464dReturn = &struct{}{}

type _ra83dc464dLoop struct {
	id        int
	breakLoop bool
}

func _ra83dc464dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra83dc464dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra83dc464dReturn {
		panic(value)
	}
}
func _ra83dc464dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra83dc464dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra83dc464dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra83dc464dLoop)
	if !_ra83dc464dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra83dc464dLoopMatches(signal _ra83dc464dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra83dc464dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra83dc464dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
func fail(message string) {
	fmt.Fprintln(os.Stderr, "mcpserver: "+strings.TrimSpace(message))
	os.Exit(1)
}
