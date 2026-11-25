package modelserver_test

import (
	"net/http/httptest"
	"reassay/modelserver"
	"testing"
	"time"
)

func _ra22a7ebc1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra22a7ebc1Return {
		panic(value)
	}
}
func _ra22a7ebc1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra22a7ebc1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra22a7ebc1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra22a7ebc1Loop)
	if !_ra22a7ebc1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra22a7ebc1LoopMatches(signal _ra22a7ebc1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra22a7ebc1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra22a7ebc1Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestSeatsBoundConcurrency(t *testing.T) {
	__ractx := &_ra480c2f33Ctx{v0: t}
	defer func() {
		value := recover()
		_ra480c2f33RecoverReturn(value)
	}()
	defer func() {
		_ra480c2f33RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra480c2f33Ctx struct {
	v0     *testing.T
	v1     *modelserver.Server
	v2     *fakeVendor
	v3     *httptest.Server
	v4     chan struct{}
	v5     string
	v6     string
	v7     chan struct{}
	v8     time.Time
	v9     chan struct{}
	v10    int
	v11    int
	defers []func()
}

func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newServer(__ractx.v0, 1)
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step2() {
	__ractx.v4 = make(chan struct{})
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step3() {
	__ractx.v2.mu.Lock()
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step4() {
	__ractx.v2.block = __ractx.v4
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step5() {
	__ractx.v2.mu.Unlock()
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step6() {
	__ractx.v5 = chatBody("req-seat-1", __ractx.v2.URL(), "one", false)
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step7() {
	__ractx.v6 = chatBody("req-seat-2", __ractx.v2.URL(), "two", false)
}
