package main

import (
	"fmt"
	"reassay/filesystem"
	"reassay/store"
	"strings"
	"time"
)

func (__ractx *_ra1ab9de36Ctx) execute() {
	__ractx._ra1ab9de36If1()
	__ractx._ra1ab9de36Range6()
	{
		__ractx.t4 = __ractx.v0
		panic(_ra1ab9de36Return)
	}
}

var _ra1ab9de36Return = &struct{}{}

type _ra1ab9de36Loop struct {
	id        int
	breakLoop bool
}

func _ra1ab9de36RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1ab9de36RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1ab9de36Return {
		panic(value)
	}
}
func _ra1ab9de36RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1ab9de36RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1ab9de36RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1ab9de36Loop)
	if !_ra1ab9de36LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1ab9de36LoopMatches(signal _ra1ab9de36Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1ab9de36All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1ab9de36Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func readRef(read filesystem.Read) *store.ReadRef {
	return &store.ReadRef{Path: read.Path, Digest: read.Digest,
		Bytes: read.Bytes, Lines: read.Lines, Offset: read.Offset,
		Limit: read.Limit, Via: read.Via, Call: read.Call, Dir: read.Dir}
}
func direction(role string) string {
	if role == "assistant" {
		return "in"
	}
	return "out"
}
func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	if len(s) > 100 {
		s = s[:100] + "…"
	}
	return s
}
func ms(d time.Duration) string {
	if d <= 0 {
		return "—"
	}
	return fmt.Sprintf("%dms", d.Milliseconds())
}
