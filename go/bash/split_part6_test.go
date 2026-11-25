package bash

import (
	"reflect"
	"testing"
)

func _rac02a3d2fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac02a3d2fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestQuotedRedirectsStayLiteralText(t *testing.T) {
	if got, want := wordList(t, `echo "a > b"`), []string{"echo", "a > b"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	if got, want := wordList(t, `echo 'x >> y'`), []string{"echo", "x >> y"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}
func TestUnquotedPipesAreTokens(t *testing.T) {
	__ractx := &_raf4eb63adCtx{v0: t}
	defer func() {
		value := recover()
		_raf4eb63adRecoverReturn(value)
	}()
	defer func() {
		_raf4eb63adRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf4eb63adCtx struct {
	v0     *testing.T
	v1     []Token
	v2     error
	v3     []Token
	v4     []string
	v5     []string
	defers []func()
}

func (__ractx *_raf4eb63adCtx) _raf4eb63adStep1() {
	__ractx.v1, __ractx.v2 = Split("echo a | wc -l")
}
func (__ractx *_raf4eb63adCtx) _raf4eb63adCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raf4eb63adCtx) _raf4eb63adStep5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raf4eb63adCtx) _raf4eb63adThen4() {
	__ractx._raf4eb63adStep5()
}
func (__ractx *_raf4eb63adCtx) _raf4eb63adIf2() {
	if __ractx._raf4eb63adCond3() {
		__ractx._raf4eb63adThen4()
	}
}
func (__ractx *_raf4eb63adCtx) _raf4eb63adStep6() {
	__ractx.v3 = []Token{{Kind: Word, Text: "echo"}, {Kind: Word,
		Text: "a"}, {Kind: Pipe, Text: ""}, {Kind: Word, Text: "wc"}, {Kind: Word, Text: "-l"}}
}
func (__ractx *_raf4eb63adCtx) _raf4eb63adCond8() bool {
	return !reflect.DeepEqual(withoutPos(__ractx.v1), withoutPos(__ractx.v3))
}
func (__ractx *_raf4eb63adCtx) _raf4eb63adStep10() {
	__ractx.v0.Fatalf("got %v want %v", __ractx.v1, __ractx.v3)
}
func (__ractx *_raf4eb63adCtx) _raf4eb63adThen9() {
	__ractx._raf4eb63adStep10()
}
func (__ractx *_raf4eb63adCtx) _raf4eb63adIf7() {
	if __ractx._raf4eb63adCond8() {
		__ractx._raf4eb63adThen9()
	}
}
func (__ractx *_raf4eb63adCtx) _raf4eb63adCond12() bool {
	return !reflect.DeepEqual(__ractx.v4, __ractx.v5)
}
func (__ractx *_raf4eb63adCtx) _raf4eb63adIfInit13() {
	__ractx.v4, __ractx.v5 = wordList(__ractx.v0, `echo "a | b"`), []string{"echo", "a | b"}
}
func (__ractx *_raf4eb63adCtx) _raf4eb63adStep15() {
	__ractx.v0.Fatalf("got %q want %q", __ractx.v4, __ractx.v5)
}
