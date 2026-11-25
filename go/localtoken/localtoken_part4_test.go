package localtoken_test

import (
	"net/http"
	"testing"
)

var _rabe4706b4Return = &struct{}{}

type _rabe4706b4Loop struct {
	id        int
	breakLoop bool
}

func _rabe4706b4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabe4706b4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabe4706b4Return {
		panic(value)
	}
}
func _rabe4706b4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabe4706b4RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabe4706b4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabe4706b4Loop)
	if !_rabe4706b4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabe4706b4LoopMatches(signal _rabe4706b4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabe4706b4All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabe4706b4Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCheck(t *testing.T) {
	__ractx := &_rab822aa3dCtx{v0: t}
	defer func() {
		value := recover()
		_rab822aa3dRecoverReturn(value)
	}()
	defer func() {
		_rab822aa3dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab822aa3dCtx struct {
	v0 *testing.T
	v1 string
	v2 []struct {
		header string
		want   bool
	}
	v3 struct {
		header string
		want   bool
	}
	v4     *http.Request
	v5     bool
	defers []func()
	t7     []struct {
		header string
		want   bool
	}
}

func (__ractx *_rab822aa3dCtx) _rab822aa3dStep1() {
	__ractx.v1 = "abc123"
}
