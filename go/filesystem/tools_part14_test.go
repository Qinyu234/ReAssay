package filesystem

import (
	"strings"
	"testing"
)

func _race9fa744All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _race9fa744Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestReadOffsetLimitAndTruncationNote(t *testing.T) {
	manager, _, _ := newManager(t, map[string]string{"a.txt": "a\nb\nc\nd\ne\n"})
	if got := manager.Read("a.txt", 3,
		2).Output; got != "3\tc\n4\td\n… (5 lines total; from line 3 only 2 lines shown)\n" {
		t.Fatalf("output = %q", got)
	}
	if got := manager.Read("a.txt", 1, 10).Output; strings.Contains(got, "… (") {
		t.Fatalf("wrote a note despite no truncation: %q", got)
	}
}
func TestReadReportsError(t *testing.T) {
	__ractx := &_rac3ababcbCtx{v0: t}
	defer func() {
		value := recover()
		_rac3ababcbRecoverReturn(value)
	}()
	defer func() {
		_rac3ababcbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac3ababcbCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     Reply
	defers []func()
}

func (__ractx *_rac3ababcbCtx) _rac3ababcbStep1() {
	__ractx.v1, _, _ = newManager(__ractx.v0, nil)
}
func (__ractx *_rac3ababcbCtx) _rac3ababcbStep2() {
	__ractx.v2 = __ractx.v1.Read("missing.txt", 1, 2000)
}
func (__ractx *_rac3ababcbCtx) _rac3ababcbCond4() bool {
	return __ractx.v2.Err == nil || !strings.HasPrefix(__ractx.v2.Err.Error(), "read: missing.txt: ")
}
func (__ractx *_rac3ababcbCtx) _rac3ababcbStep6() {
	__ractx.v0.Fatalf("err = %v", __ractx.v2.Err)
}
func (__ractx *_rac3ababcbCtx) _rac3ababcbThen5() {
	__ractx._rac3ababcbStep6()
}
func (__ractx *_rac3ababcbCtx) _rac3ababcbIf3() {
	if __ractx._rac3ababcbCond4() {
		__ractx._rac3ababcbThen5()
	}
}
func (__ractx *_rac3ababcbCtx) _rac3ababcbCond8() bool {
	return __ractx.v2.Exit != 1
}
func (__ractx *_rac3ababcbCtx) _rac3ababcbStep10() {
	__ractx.v0.Fatalf("exit = %d", __ractx.v2.Exit)
}
func (__ractx *_rac3ababcbCtx) _rac3ababcbThen9() {
	__ractx._rac3ababcbStep10()
}
func (__ractx *_rac3ababcbCtx) _rac3ababcbIf7() {
	if __ractx._rac3ababcbCond8() {
		__ractx._rac3ababcbThen9()
	}
}
func (__ractx *_rac3ababcbCtx) execute() {
	__ractx._rac3ababcbStep1()
	__ractx._rac3ababcbStep2()
	__ractx._rac3ababcbIf3()
	__ractx._rac3ababcbIf7()
}

var _rac3ababcbReturn = &struct{}{}

type _rac3ababcbLoop struct {
	id        int
	breakLoop bool
}
