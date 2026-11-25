package auth_test

import (
	"reassay/auth"
	"strings"
	"testing"
)

func (__ractx *_ra89f6012bCtx) _ra89f6012bLoop24() {
	__ractx._ra89f6012bIf25()
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bPost29() {
	__ractx.v5++
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bFor21() {
	__ractx._ra89f6012bInit22()
	for __ractx._ra89f6012bCond23() {
		if _ra89f6012bRunLoop(2, func() {
			__ractx._ra89f6012bLoop24()
		}) {
			return
		}
		__ractx._ra89f6012bPost29()
	}
}
func (__ractx *_ra89f6012bCtx) execute() {
	__ractx._ra89f6012bStep1()
	__ractx._ra89f6012bIf2()
	__ractx._ra89f6012bFor6()
	__ractx._ra89f6012bStep16()
	__ractx._ra89f6012bIf17()
	__ractx._ra89f6012bFor21()
}

var _ra89f6012bReturn = &struct{}{}

type _ra89f6012bLoop struct {
	id        int
	breakLoop bool
}

func _ra89f6012bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra89f6012bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra89f6012bReturn {
		panic(value)
	}
}
func _ra89f6012bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra89f6012bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra89f6012bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra89f6012bLoop)
	if !_ra89f6012bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra89f6012bLoopMatches(signal _ra89f6012bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra89f6012bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra89f6012bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestExternalUnlimitedWithinFinite(t *testing.T) {
	finite := grant(t, auth.Options{Read: []string{"**"}, MaxBytes: 100})
	unlimited := grant(t, auth.Options{Read: []string{"**"}, MaxBytes: -1})
	err := unlimited.Within(finite)
	if err == nil {
		t.Fatal("a finite parent must not contain unlimited child rights")
	}
	if !strings.Contains(err.Error(), "unlimited") {
		t.Fatalf("error should mention the unlimited difference, got: %v", err)
	}
}
