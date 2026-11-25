package agent

import (
	"strings"
	"testing"
)

func _ra62c0c3a2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra62c0c3a2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra62c0c3a2Return {
		panic(value)
	}
}
func _ra62c0c3a2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra62c0c3a2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra62c0c3a2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra62c0c3a2Loop)
	if !_ra62c0c3a2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra62c0c3a2LoopMatches(signal _ra62c0c3a2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra62c0c3a2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra62c0c3a2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestFormatForModelNoNoteWhenNotTruncated(t *testing.T) {
	got := formatForModel(Result{Output: "short output"})
	if got != "short output" {
		t.Fatalf("should not add a note: %q", got)
	}
}
func TestTruncateManyLines(t *testing.T) {
	__ractx := &_ra8bdea3ceCtx{v0: t}
	defer func() {
		value := recover()
		_ra8bdea3ceRecoverReturn(value)
	}()
	defer func() {
		_ra8bdea3ceRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8bdea3ceCtx struct {
	v0     *testing.T
	v1     string
	v2     Result
	v3     int
	v4     []byte
	v5     error
	defers []func()
}

func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceStep1() {
	__ractx.v1 = strings.Repeat("x\n", maxLines+100)
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceStep2() {
	__ractx.v2 = truncate(__ractx.v1)
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceCond4() bool {
	return !__ractx.v2.Truncated || __ractx.v2.FullPath == ""
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceStep6() {
	__ractx.v0.Fatalf("should truncate and save full text: %+v", __ractx.v2.Truncated)
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceThen5() {
	__ractx._ra8bdea3ceStep6()
}
