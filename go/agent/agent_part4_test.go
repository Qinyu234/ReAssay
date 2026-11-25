package agent

import (
	"net/http/httptest"
	"testing"
)

type _ra2e40c336Loop struct {
	id        int
	breakLoop bool
}

func _ra2e40c336RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2e40c336RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2e40c336Return {
		panic(value)
	}
}
func _ra2e40c336RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2e40c336RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2e40c336RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2e40c336Loop)
	if !_ra2e40c336LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2e40c336LoopMatches(signal _ra2e40c336Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2e40c336All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2e40c336Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestRunReportsBadArguments(t *testing.T) {
	__ractx := &_rafc970db3Ctx{v0: t}
	defer func() {
		value := recover()
		_rafc970db3RecoverReturn(value)
	}()
	defer func() {
		_rafc970db3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rafc970db3Ctx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     *[]map[string]any
	v3     *fakeExec
	v4     *Runner
	v5     error
	v6     []any
	v7     map[string]any
	defers []func()
}

func (__ractx *_rafc970db3Ctx) _rafc970db3Step1() {
	__ractx.v1, __ractx.v2 = script(__ractx.v0, [][]string{toolCallRound("c1",
		`{"comm`, `and":`), textRound("let me fix that")})
}
func (__ractx *_rafc970db3Ctx) _rafc970db3Step2() {
	__ractx.v3 = &fakeExec{}
}
func (__ractx *_rafc970db3Ctx) _rafc970db3Step3() {
	__ractx.v4 = newRunner(__ractx.v1.URL, __ractx.v3)
}
func (__ractx *_rafc970db3Ctx) _rafc970db3Cond5() bool {
	return __ractx.v5 != nil
}
