package scheduler

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func (__ractx *_ra15f119fCtx) execute() {
	{
		__ractx.v1 = *new(int32)
	}
	__ractx._ra15f119fStep1()
	{
		deferFn := __ractx.v3
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra15f119fStep2()
	__ractx._ra15f119fIf3()
	__ractx._ra15f119fIf7()
}

var _ra15f119fReturn = &struct{}{}

type _ra15f119fLoop struct {
	id        int
	breakLoop bool
}

func _ra15f119fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra15f119fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra15f119fReturn {
		panic(value)
	}
}
func _ra15f119fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra15f119fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra15f119fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra15f119fLoop)
	if !_ra15f119fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra15f119fLoopMatches(signal _ra15f119fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra15f119fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra15f119fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestWildcardWriteOrdersRead(t *testing.T) {
	var written int32
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	outcomes := New(Limits{MaxParallel: 2}).Run(ctx, []Task{{ID: "bash",
		WritePaths: []string{"*"}, Run: func(context.Context) (any, error) {
			atomic.StoreInt32(&written, 1)
			return "barrier", nil
		}}, {ID: "read", ReadPaths: []string{"deep/path.txt"}, Run: func(context.Context) (any, error) {
		if atomic.LoadInt32(&written) != 1 {
			return nil, errors.New("read started before the wildcard write completed")
		}
		return "after-barrier", nil
	}}})
	if outcomes[0].Err != nil || outcomes[1].Err != nil {
		t.Fatalf("wildcard ordering failed: %v / %v", outcomes[0].Err, outcomes[1].Err)
	}
}
