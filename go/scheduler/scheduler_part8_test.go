package scheduler

import (
	"context"
	"errors"
	"testing"
	"time"
)

func _rab2d4e883Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestMaxParallelLimit(t *testing.T) {
	started := make(chan string, 3)
	release := make(chan struct{})
	run := func(name string) func(context.Context) (any, error) {
		return func(ctx context.Context) (any, error) {
			started <- name
			select {
			case <-release:
				return name, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	results := make(chan []Outcome, 1)
	go func() {
		results <- New(Limits{MaxParallel: 2}).Run(ctx, []Task{{ID: "a",
			Run: run("a")}, {ID: "b", Run: run("b")}, {ID: "c", Run: run("c")}})
	}()
	<-started
	<-started
	extra := ""
	select {
	case extra = <-started:
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	var outcomes []Outcome
	select {
	case outcomes = <-results:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after the release")
	}
	if extra != "" {
		t.Fatalf("third task %q started while MaxParallel was 2", extra)
	}
	if len(outcomes) != 3 {
		t.Fatalf("outcome count = %d, want 3", len(outcomes))
	}
	for index, outcome := range outcomes {
		if outcome.Err != nil {
			t.Fatalf("outcome %d failed: %v", index, outcome.Err)
		}
	}
}
func TestTaskTimeout(t *testing.T) {
	__ractx := &_radf54827fCtx{v0: t}
	defer func() {
		value := recover()
		_radf54827fRecoverReturn(value)
	}()
	defer func() {
		_radf54827fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _radf54827fCtx struct {
	v0     *testing.T
	v1     []Outcome
	defers []func()
}

func (__ractx *_radf54827fCtx) _radf54827fStep1() {
	__ractx.v1 = New(Limits{MaxParallel: 1,
		TaskTimeout: 30 * time.Millisecond}).Run(context.Background(),
		[]Task{{ID: "blocked", Run: func(ctx context.Context) (any, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}}})
}
func (__ractx *_radf54827fCtx) _radf54827fCond3() bool {
	return !errors.Is(__ractx.v1[0].Err, context.DeadlineExceeded)
}
func (__ractx *_radf54827fCtx) _radf54827fStep5() {
	__ractx.v0.Fatalf("timeout error = %v, want context.DeadlineExceeded", __ractx.v1[0].Err)
}
func (__ractx *_radf54827fCtx) _radf54827fThen4() {
	__ractx._radf54827fStep5()
}
func (__ractx *_radf54827fCtx) _radf54827fIf2() {
	if __ractx._radf54827fCond3() {
		__ractx._radf54827fThen4()
	}
}
func (__ractx *_radf54827fCtx) _radf54827fCond7() bool {
	return __ractx.v1[0].Started.IsZero() || __ractx.v1[0].Ended.IsZero()
}
