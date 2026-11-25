package scheduler

import (
	"context"
	"testing"
	"time"
)

func TestParallelReadsOverlap(t *testing.T) {
	__ractx := &_ra286bad8aCtx{v0: t}
	defer func() {
		value := recover()
		_ra286bad8aRecoverReturn(value)
	}()
	defer func() {
		_ra286bad8aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra286bad8aCtx struct {
	v0     *testing.T
	v1     int32
	v2     chan struct{}
	v3     func(label string) func(context.Context) (any, error)
	v4     context.Context
	v5     context.CancelFunc
	v6     []Outcome
	defers []func()
}

func (__ractx *_ra286bad8aCtx) _ra286bad8aStep1() {
	__ractx.v2 = make(chan struct{})
	__ractx.v3 = func(label string) func(context.Context) (any, error) {
		return func(ctx context.Context) (any, error) {
			return (&reassayLitc07b319aCapture{v0: __ractx, v1: label, v2: ctx}).reassayLitc07b319a(ctx)
		}

	}
	__ractx.v4, __ractx.v5 = context.WithTimeout(context.Background(), 2*time.Second)
}
func (__ractx *_ra286bad8aCtx) _ra286bad8aStep2() {
	__ractx.v6 = New(Limits{MaxParallel: 2}).Run(__ractx.v4,
		[]Task{{ID: "read-a", ReadPaths: []string{"a.txt"},
			Run: __ractx.v3("a")}, {ID: "read-b", ReadPaths: []string{"b.txt"}, Run: __ractx.v3("b")}})
}
func (__ractx *_ra286bad8aCtx) _ra286bad8aCond4() bool {
	return __ractx.v6[0].Err != nil || __ractx.v6[1].Err != nil
}
func (__ractx *_ra286bad8aCtx) _ra286bad8aStep6() {
	__ractx.v0.Fatalf("parallel reads did not overlap: %v / %v", __ractx.v6[0].Err, __ractx.v6[1].Err)
}
func (__ractx *_ra286bad8aCtx) _ra286bad8aThen5() {
	__ractx._ra286bad8aStep6()
}
func (__ractx *_ra286bad8aCtx) _ra286bad8aIf3() {
	if __ractx._ra286bad8aCond4() {
		__ractx._ra286bad8aThen5()
	}
}
func (__ractx *_ra286bad8aCtx) _ra286bad8aCond8() bool {
	return __ractx.v6[0].Value != "a" || __ractx.v6[1].Value != "b"
}
func (__ractx *_ra286bad8aCtx) _ra286bad8aStep10() {
	__ractx.v0.Fatalf("values = %v / %v, want a / b", __ractx.v6[0].Value, __ractx.v6[1].Value)
}
func (__ractx *_ra286bad8aCtx) _ra286bad8aThen9() {
	__ractx._ra286bad8aStep10()
}
func (__ractx *_ra286bad8aCtx) _ra286bad8aIf7() {
	if __ractx._ra286bad8aCond8() {
		__ractx._ra286bad8aThen9()
	}
}
func (__ractx *_ra286bad8aCtx) execute() {
	{
		__ractx.v1 = *new(int32)
	}
	__ractx._ra286bad8aStep1()
	{
		deferFn := __ractx.v5
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra286bad8aStep2()
	__ractx._ra286bad8aIf3()
	__ractx._ra286bad8aIf7()
}

var _ra286bad8aReturn = &struct{}{}

type _ra286bad8aLoop struct {
	id        int
	breakLoop bool
}
