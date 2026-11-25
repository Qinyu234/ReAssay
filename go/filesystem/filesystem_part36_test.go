package filesystem

import (
	"context"
	"strings"
	"testing"
)

func _raadf2bf33All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raadf2bf33Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestPipeIntoRedirect(t *testing.T) {
	manager, w, _ := newManager(t, map[string]string{"a.txt": "b\na\n"})
	runScript(t, manager, "cat a.txt | sort > sorted.txt")
	if got := readFile(t, w, "sorted.txt"); got != "a\nb\n" {
		t.Fatalf("content = %q", got)
	}
}
func TestRefusals(t *testing.T) {
	__ractx := &_rae1713bCtx{v0: t}
	defer func() {
		value := recover()
		_rae1713bRecoverReturn(value)
	}()
	defer func() {
		_rae1713bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rae1713bCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     map[string]string
	v3     string
	v4     string
	v5     Reply
	v6     map[string]string
	v7     string
	v8     string
	v9     Reply
	defers []func()
	t11    map[string]string
	t12    map[string]string
}

func (__ractx *_rae1713bCtx) _rae1713bStep1() {
	__ractx.v1, _, _ = newManager(__ractx.v0, map[string]string{"a.txt": "x\n"})
}
func (__ractx *_rae1713bCtx) _rae1713bStep2() {
	__ractx.v2 = map[string]string{"ls > out.txt": "redirect needs a stdout command",
		"echo a && && b":    "&& needs a command before it",
		"echo a &&":         "&& needs a command after it",
		"cat a.txt | tee x": "tee is not implemented yet; write the stage output with a redirect instead"}
}
func (__ractx *_rae1713bCtx) _rae1713bRangeValue4() {
	__ractx.t11 = __ractx.v2
}
func (__ractx *_rae1713bCtx) _rae1713bStep6() {
	__ractx.v5 = __ractx.v1.Run(context.Background(), __ractx.v3, "")
}
func (__ractx *_rae1713bCtx) _rae1713bCond8() bool {
	return __ractx.v5.Err == nil
}
func (__ractx *_rae1713bCtx) _rae1713bStep10() {
	__ractx.v0.Errorf("%q was accepted", __ractx.v3)
}
func (__ractx *_rae1713bCtx) _rae1713bThen9() {
	__ractx._rae1713bStep10()
	panic(_rae1713bLoop{id: 1, breakLoop: false})
}
func (__ractx *_rae1713bCtx) _rae1713bIf7() {
	if __ractx._rae1713bCond8() {
		__ractx._rae1713bThen9()
	}
}
func (__ractx *_rae1713bCtx) _rae1713bCond12() bool {
	return !strings.Contains(__ractx.v5.Err.Error(), __ractx.v4)
}
func (__ractx *_rae1713bCtx) _rae1713bStep14() {
	__ractx.v0.Errorf("%q error = %v, want %q", __ractx.v3, __ractx.v5.Err, __ractx.v4)
}
func (__ractx *_rae1713bCtx) _rae1713bThen13() {
	__ractx._rae1713bStep14()
}
