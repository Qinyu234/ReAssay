package main

import (
	"fmt"
	"strings"
)

func (__ractx *_ra935f274Ctx) _ra935f274If24() {
	if __ractx._ra935f274Cond25() {
		__ractx._ra935f274Then26()
	}
}
func (__ractx *_ra935f274Ctx) execute() {
	{
		__ractx.v2 = *new([]string)
	}
	__ractx._ra935f274If1()
	__ractx._ra935f274If5()
	__ractx._ra935f274If24()
	{
		__ractx.t1 = strings.Join(__ractx.v2, " · ")
		panic(_ra935f274Return)
	}
}

var _ra935f274Return = &struct{}{}

type _ra935f274Loop struct {
	id        int
	breakLoop bool
}

func _ra935f274RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra935f274RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra935f274Return {
		panic(value)
	}
}
func _ra935f274RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra935f274RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra935f274RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra935f274Loop)
	if !_ra935f274LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra935f274LoopMatches(signal _ra935f274Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra935f274All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra935f274Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func unique(items []string) []string {
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		if seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}
func indentTail(s string) string {
	s = strings.TrimRight(s, "\n")
	lines := strings.Split(s, "\n")
	if len(lines) <= 3 {
		return s
	}
	return strings.Join(lines[:3], "\n    ") + fmt.Sprintf("\n    ... (%d lines total)", len(lines))
}
