package scheduler

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func _ra286bad8aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra286bad8aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra286bad8aReturn {
		panic(value)
	}
}
func _ra286bad8aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra286bad8aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra286bad8aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra286bad8aLoop)
	if !_ra286bad8aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra286bad8aLoopMatches(signal _ra286bad8aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra286bad8aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra286bad8aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestWriteThenReadOrdering(t *testing.T) {
	__ractx := &_rabbab4286Ctx{v0: t}
	defer func() {
		value := recover()
		_rabbab4286RecoverReturn(value)
	}()
	defer func() {
		_rabbab4286RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rabbab4286Ctx struct {
	v0     *testing.T
	v1     int32
	v2     context.Context
	v3     context.CancelFunc
	v4     []Outcome
	defers []func()
}

func (__ractx *_rabbab4286Ctx) _rabbab4286Step1() {
	__ractx.v2, __ractx.v3 = context.WithTimeout(context.Background(), 2*time.Second)
}
func (__ractx *_rabbab4286Ctx) _rabbab4286Step2() {
	__ractx.v4 = New(Limits{MaxParallel: 2}).Run(__ractx.v2,
		[]Task{{ID: "write", WritePaths: []string{"a.txt"}, Run: func(context.Context) (any, error) {
			atomic.StoreInt32(&__ractx.v1, 1)
			return "written", nil
		}}, {ID: "read", ReadPaths: []string{"a.txt"}, Run: func(context.Context) (any, error) {
			if atomic.LoadInt32(&__ractx.v1) != 1 {
				return nil, errors.New("read started before write completed")
			}
			return "visible", nil
		}}})
}
func (__ractx *_rabbab4286Ctx) _rabbab4286Cond4() bool {
	return __ractx.v4[0].Err != nil || __ractx.v4[1].Err != nil
}
func (__ractx *_rabbab4286Ctx) _rabbab4286Step6() {
	__ractx.v0.Fatalf("write/read ordering failed: %v / %v", __ractx.v4[0].Err, __ractx.v4[1].Err)
}
func (__ractx *_rabbab4286Ctx) _rabbab4286Then5() {
	__ractx._rabbab4286Step6()
}
