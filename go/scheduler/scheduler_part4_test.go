package scheduler

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func _rabbab4286All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabbab4286Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestReadThenWriteOrdering(t *testing.T) {
	__ractx := &_ra15f119fCtx{v0: t}
	defer func() {
		value := recover()
		_ra15f119fRecoverReturn(value)
	}()
	defer func() {
		_ra15f119fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra15f119fCtx struct {
	v0     *testing.T
	v1     int32
	v2     context.Context
	v3     context.CancelFunc
	v4     []Outcome
	defers []func()
}

func (__ractx *_ra15f119fCtx) _ra15f119fStep1() {
	__ractx.v2, __ractx.v3 = context.WithTimeout(context.Background(), 2*time.Second)
}
func (__ractx *_ra15f119fCtx) _ra15f119fStep2() {
	__ractx.v4 = New(Limits{MaxParallel: 2}).Run(__ractx.v2,
		[]Task{{ID: "read", ReadPaths: []string{"a.txt"}, Run: func(context.Context) (any, error) {
			atomic.StoreInt32(&__ractx.v1, 1)
			return "read", nil
		}}, {ID: "write", WritePaths: []string{"a.txt"}, Run: func(context.Context) (any, error) {
			if atomic.LoadInt32(&__ractx.v1) != 1 {
				return nil, errors.New("write started before read completed")
			}
			return "written", nil
		}}})
}
func (__ractx *_ra15f119fCtx) _ra15f119fCond4() bool {
	return __ractx.v4[0].Err != nil || __ractx.v4[1].Err != nil
}
func (__ractx *_ra15f119fCtx) _ra15f119fStep6() {
	__ractx.v0.Fatalf("read/write ordering failed: %v / %v", __ractx.v4[0].Err, __ractx.v4[1].Err)
}
func (__ractx *_ra15f119fCtx) _ra15f119fThen5() {
	__ractx._ra15f119fStep6()
}
func (__ractx *_ra15f119fCtx) _ra15f119fIf3() {
	if __ractx._ra15f119fCond4() {
		__ractx._ra15f119fThen5()
	}
}
func (__ractx *_ra15f119fCtx) _ra15f119fCond8() bool {
	return __ractx.v4[1].Started.Before(__ractx.v4[0].Ended)
}
func (__ractx *_ra15f119fCtx) _ra15f119fStep10() {
	__ractx.v0.Fatalf("write started %v before read ended %v", __ractx.v4[1].Started, __ractx.v4[0].Ended)
}
func (__ractx *_ra15f119fCtx) _ra15f119fThen9() {
	__ractx._ra15f119fStep10()
}
func (__ractx *_ra15f119fCtx) _ra15f119fIf7() {
	if __ractx._ra15f119fCond8() {
		__ractx._ra15f119fThen9()
	}
}
