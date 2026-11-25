package agent

import (
	"net/http/httptest"
	"testing"
)

func _rafc970db3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafc970db3RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafc970db3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafc970db3Loop)
	if !_rafc970db3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafc970db3LoopMatches(signal _rafc970db3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafc970db3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafc970db3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestRunStopsAfterMaxSteps(t *testing.T) {
	__ractx := &_ra4040b74Ctx{v0: t}
	defer func() {
		value := recover()
		_ra4040b74RecoverReturn(value)
	}()
	defer func() {
		_ra4040b74RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra4040b74Ctx struct {
	v0     *testing.T
	v1     [][]string
	v2     int
	v3     *httptest.Server
	v4     *Runner
	v5     error
	defers []func()
	t7     [][]string
}

func (__ractx *_ra4040b74Ctx) _ra4040b74Step1() {
	__ractx.v1 = make([][]string, 10)
}
func (__ractx *_ra4040b74Ctx) _ra4040b74RangeValue3() {
	__ractx.t7 = __ractx.v1
}
func (__ractx *_ra4040b74Ctx) _ra4040b74Step5() {
	__ractx.v1[__ractx.v2] = toolCallRound("c", `{"command":`, `"echo x"}`)
}
func (__ractx *_ra4040b74Ctx) _ra4040b74Loop4() {
	__ractx._ra4040b74Step5()
}
func (__ractx *_ra4040b74Ctx) _ra4040b74Range2() {
	__ractx._ra4040b74RangeValue3()
	for __ractx.v2 = range __ractx.t7 {
		if _ra4040b74RunLoop(1, func() {
			__ractx._ra4040b74Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra4040b74Ctx) _ra4040b74Step6() {
	__ractx.v3, _ = script(__ractx.v0, __ractx.v1)
}
func (__ractx *_ra4040b74Ctx) _ra4040b74Step7() {
	__ractx.v4 = newRunner(__ractx.v3.URL, &fakeExec{})
}
func (__ractx *_ra4040b74Ctx) _ra4040b74Step8() {
	__ractx.v4.MaxSteps = 3
}
