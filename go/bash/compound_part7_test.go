package bash

import "testing"

func _ra50b9d0a6LoopMatches(signal _ra50b9d0a6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra50b9d0a6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra50b9d0a6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestNestedGroupsParse(t *testing.T) {
	cases := []string{"( echo a; ( echo b; echo c ) )",
		"{ ( echo a ); }", "( ( echo a ) )", "( { cd d; echo x; } && cat y )", "! { cd d; echo x; }"}
	for _, script := range cases {
		atoms := parseAtoms(t, script)
		if len(atoms) == 0 {
			t.Errorf("%q parsed into no atoms", script)
		}
	}
}
func TestUnclosedGroupsAreRejected(t *testing.T) {
	__ractx := &_ra6cd0ed07Ctx{v0: t}
	defer func() {
		value := recover()
		_ra6cd0ed07RecoverReturn(value)
	}()
	defer func() {
		_ra6cd0ed07RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra6cd0ed07Ctx struct {
	v0     *testing.T
	v1     map[string]string
	v2     string
	v3     string
	v4     error
	defers []func()
	t6     map[string]string
}

func (__ractx *_ra6cd0ed07Ctx) _ra6cd0ed07Step1() {
	__ractx.v1 = map[string]string{"( echo hi": "unclosed (",
		"{ echo hi;": "unclosed {", "( echo ( hi )": "must start a command",
		"( echo hi && ( cat x )": "unclosed (", "{ cd sub; cat x;": "unclosed {",
		"echo hi )": ") without matching (", "echo hi; }": "} without matching {",
		"{ echo hi }":    "brace group needs ';' before '}'",
		"( )":            "paren group needs at least one command",
		"{ ; }":          "; needs a command before it",
		"( echo hi && )": "&& needs a command after it",
		"!":              "! needs a command after it", "!! echo hi": "!! is not supported",
		"! ! echo hi": "!! is not supported", "( cat x ) | wc -l": "group cannot be a pipe stage"}
}
func (__ractx *_ra6cd0ed07Ctx) _ra6cd0ed07RangeValue3() {
	__ractx.t6 = __ractx.v1
}
func (__ractx *_ra6cd0ed07Ctx) _ra6cd0ed07Step5() {
	_, __ractx.v4 = ParseScript(__ractx.v2)
}
func (__ractx *_ra6cd0ed07Ctx) _ra6cd0ed07Cond7() bool {
	return __ractx.v4 == nil
}
func (__ractx *_ra6cd0ed07Ctx) _ra6cd0ed07Step9() {
	__ractx.v0.Errorf("%q was accepted", __ractx.v2)
}
func (__ractx *_ra6cd0ed07Ctx) _ra6cd0ed07Then8() {
	__ractx._ra6cd0ed07Step9()
	panic(_ra6cd0ed07Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra6cd0ed07Ctx) _ra6cd0ed07If6() {
	if __ractx._ra6cd0ed07Cond7() {
		__ractx._ra6cd0ed07Then8()
	}
}
