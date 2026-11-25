package bash

import (
	"errors"
	"reassay/world"
	"strings"
)

type _ra158d593dLoop struct {
	id        int
	breakLoop bool
}

func _ra158d593dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra158d593dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra158d593dReturn {
		panic(value)
	}
}
func _ra158d593dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra158d593dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra158d593dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra158d593dLoop)
	if !_ra158d593dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra158d593dLoopMatches(signal _ra158d593dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra158d593dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra158d593dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}

var ErrWorldMayBeDirty = errors.New("an external program changed the world, but this change cannot be recorded")

func stateTamperedError(before, after world.StateFingerprint) (result1 error) {
	__ractx := &_ra59d10e7cCtx{v0: before, v1: after}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra59d10e7cRecoverReturn(value)
	}()
	defer func() {
		_ra59d10e7cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra59d10e7cCtx struct {
	v0     world.StateFingerprint
	v1     world.StateFingerprint
	t2     error
	v3     []string
	v4     strings.Builder
	v5     int
	v6     string
	v7     bool
	v8     string
	defers []func()
	t10    []string
	t11    []string
}

func (__ractx *_ra59d10e7cCtx) _ra59d10e7cStep1() {
	__ractx.v3 = __ractx.v1.Changed(__ractx.v0)
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cStep2() {
	__ractx.v4.WriteString("After the external program returned, the .reassay/ state fin" +
		"gerprint changed. This external change was not recorded in t" + "he command chain.\n\n")
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cCond4() bool {
	return len(__ractx.v3) == 0
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cStep6() {
	__ractx.v4.WriteString("Changed files: cannot locate them file by file (the aggregat" +
		"e digest changed, but the per-file comparison shows no diffe" +
		"rence; this may be a test stub, or the state was concurrentl" + "y modified during the scan).\n")
}
