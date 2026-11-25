package store

import (
	"strings"
	"testing"
)

func (__ractx *_ra8a66c124Ctx) execute() {
	__ractx._ra8a66c124Step1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra8a66c124Step2()
	__ractx._ra8a66c124If3()
	__ractx._ra8a66c124Step7()
	__ractx._ra8a66c124If8()
	__ractx._ra8a66c124If12()
}

var _ra8a66c124Return = &struct{}{}

type _ra8a66c124Loop struct {
	id        int
	breakLoop bool
}

func _ra8a66c124RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8a66c124RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8a66c124Return {
		panic(value)
	}
}
func _ra8a66c124RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8a66c124RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8a66c124RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8a66c124Loop)
	if !_ra8a66c124LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8a66c124LoopMatches(signal _ra8a66c124Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8a66c124All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8a66c124Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestTextKeyHasNoPrefixLength(t *testing.T) {
	st := openTest(t)
	defer st.Close()
	long := strings.Repeat("session-", 60)
	insertSession(t, st, long, "deepseek", "long")
	other := long + "-x"
	insertSession(t, st, other, "deepseek", "longer")
	if _, err := st.Load(long); err != nil {
		t.Fatalf("long primary key cannot be read back: %v", err)
	}
	if _, err := st.Load(other); err != nil {
		t.Fatalf("long primary key with a different suffix cannot be read back: %v", err)
	}
}
func TestIntegersAreExact(t *testing.T) {
	__ractx := &_ra947fc8fcCtx{v0: t}
	defer func() {
		value := recover()
		_ra947fc8fcRecoverReturn(value)
	}()
	defer func() {
		_ra947fc8fcRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
