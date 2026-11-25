package executor

import (
	"testing"
)

func _ra89898d91RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra89898d91Return {
		panic(value)
	}
}
func _ra89898d91RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra89898d91RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra89898d91RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra89898d91Loop)
	if !_ra89898d91LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra89898d91LoopMatches(signal _ra89898d91Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra89898d91All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra89898d91Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestPlanRejectsMalformedAndUnknown(t *testing.T) {
	capability, err := localCapability("s1")
	if err != nil {
		t.Fatalf("create default capability: %v", err)
	}
	e := &Executor{}
	cases := []struct {
		name string
		call Call
		want string
	}{{"bad arguments", Call{ID: "c1", Name: "read", Arguments: `{`},
		"cannot read arguments"}, {"empty path", Call{ID: "c2",
		Name: "write", Arguments: `{"path":""}`}, "path is empty"},
		{"unknown tool", Call{ID: "c3", Name: "nosuch", Arguments: `{}`}, "unknown tool"}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			(&reassayLitc9030683Capture{v0: capability,
				v1: e, v2: tc}).reassayLitc9030683(t)
		})
	}
}
