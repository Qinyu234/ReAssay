package bash

import "testing"

func _ra83a6670eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra83a6670eReturn {
		panic(value)
	}
}
func _ra83a6670eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra83a6670eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra83a6670eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra83a6670eLoop)
	if !_ra83a6670eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra83a6670eLoopMatches(signal _ra83a6670eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra83a6670eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra83a6670eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestOperatorsAreTokens(t *testing.T) {
	__ractx := &_ra206b858aCtx{v0: t}
	defer func() {
		value := recover()
		_ra206b858aRecoverReturn(value)
	}()
	defer func() {
		_ra206b858aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra206b858aCtx struct {
	v0     *testing.T
	v1     map[string][]Token
	v2     string
	v3     []Token
	v4     []Token
	v5     error
	defers []func()
	t7     map[string][]Token
}

func (__ractx *_ra206b858aCtx) _ra206b858aStep1() {
	__ractx.v1 = map[string][]Token{"a && b": {{Kind: Word,
		Text: "a"}, {Kind: And, Text: ""}, {Kind: Word, Text: "b"}},
		"a || b": {{Kind: Word, Text: "a"}, {Kind: Or, Text: ""},
			{Kind: Word, Text: "b"}}, "a; b": {{Kind: Word, Text: "a"}, {Kind: Semi, Text: ""}, {Kind: Word, Text: "b"}}}
}
func (__ractx *_ra206b858aCtx) _ra206b858aRangeValue3() {
	__ractx.t7 = __ractx.v1
}
func (__ractx *_ra206b858aCtx) _ra206b858aStep5() {
	__ractx.v4, __ractx.v5 = Split(__ractx.v2)
}
func (__ractx *_ra206b858aCtx) _ra206b858aCond7() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra206b858aCtx) _ra206b858aStep9() {
	__ractx.v0.Fatalf("Split(%q): %v", __ractx.v2, __ractx.v5)
}
func (__ractx *_ra206b858aCtx) _ra206b858aThen8() {
	__ractx._ra206b858aStep9()
}
func (__ractx *_ra206b858aCtx) _ra206b858aIf6() {
	if __ractx._ra206b858aCond7() {
		__ractx._ra206b858aThen8()
	}
}
