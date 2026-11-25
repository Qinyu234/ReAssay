package modelserver_test

import (
	"net/http"
	"net/http/httptest"
	"reassay/modelserver"
	"testing"
)

func (__ractx *_rab7020523Ctx) _rab7020523If22() {
	if __ractx._rab7020523Cond23() {
		__ractx._rab7020523Then24()
	}
}
func (__ractx *_rab7020523Ctx) execute() {
	__ractx._rab7020523Step1()
	__ractx._rab7020523Step2()
	__ractx._rab7020523If3()
	__ractx._rab7020523Step8()
	__ractx._rab7020523If9()
	{
		__ractx.v9 = *new(modelserver.ChatResponse)
	}
	__ractx._rab7020523If13()
	__ractx._rab7020523If18()
	__ractx._rab7020523If22()
}

var _rab7020523Return = &struct{}{}

type _rab7020523Loop struct {
	id        int
	breakLoop bool
}

func _rab7020523RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab7020523RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab7020523Return {
		panic(value)
	}
}
func _rab7020523RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab7020523RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab7020523RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab7020523Loop)
	if !_rab7020523LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab7020523LoopMatches(signal _rab7020523Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab7020523All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab7020523Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestSameIDDifferentContentConflicts(t *testing.T) {
	__ractx := &_ra22a7ebc1Ctx{v0: t}
	defer func() {
		value := recover()
		_ra22a7ebc1RecoverReturn(value)
	}()
	defer func() {
		_ra22a7ebc1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra22a7ebc1Ctx struct {
	v0     *testing.T
	v1     *modelserver.Server
	v2     *fakeVendor
	v3     *httptest.Server
	v4     string
	v5     string
	v6     *http.Response
	v7     []byte
	v8     *http.Response
	v9     []byte
	defers []func()
}
