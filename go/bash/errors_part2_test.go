package bash

import (
	"reassay/world"
	"strings"
	"testing"
)

func TestReplaceHostRootLeavesOtherTextAlone(t *testing.T) {
	const root = `C:\Users\x\proj`
	texts := []string{"", "hello world\n", `C:\other\path\a.go:1:1: nope`,
		`a\b\c and /a/b/c`, "multibyte: content outside the world root 🙂\n", `C:\Users\x\project-other\a.go`}
	for _, text := range texts {
		out := replaceHostRoot(text, root, "/alice/proj")
		if text == `C:\Users\x\project-other\a.go` {
			if strings.Contains(out, root) {
				t.Fatalf("text matched by prefix still contains the host root: %q", out)
			}
			continue
		}
		if out != text {
			t.Fatalf("unrelated text was modified: %q -> %q", text, out)
		}
	}
}
func TestHideHostRootTextUsesWorldRootAndMount(t *testing.T) {
	__ractx := &_raccb94b9aCtx{v0: t}
	defer func() {
		value := recover()
		_raccb94b9aRecoverReturn(value)
	}()
	defer func() {
		_raccb94b9aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raccb94b9aCtx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     Mount
	v4     string
	v5     string
	v6     string
	v7     string
	v8     string
	v9     string
	v10    string
	v11    string
	v12    string
	defers []func()
	t14    []string
}

func (__ractx *_raccb94b9aCtx) _raccb94b9aStep1() {
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aStep5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aThen4() {
	__ractx._raccb94b9aStep5()
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aIf2() {
	if __ractx._raccb94b9aCond3() {
		__ractx._raccb94b9aThen4()
	}
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aStep6() {
	__ractx.v3 = testMount()
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aRangeValue8() {
	__ractx.t14 = []string{`\`, "/"}
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aStep10() {
	__ractx.v5 = __ractx.v1.Root() + __ractx.v4 + "a.go:3:1: undefined: y"
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aStep11() {
	__ractx.v6 = HideHostRootText(__ractx.v1, __ractx.v3, __ractx.v5)
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aCond13() bool {
	return strings.Contains(__ractx.v6, __ractx.v1.Root())
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aStep15() {
	__ractx.v0.Fatalf("output still contains host root %q: %q", __ractx.v1.Root(), __ractx.v6)
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aThen14() {
	__ractx._raccb94b9aStep15()
}
