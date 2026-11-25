package scheduler

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestCancellationStopsNewTasksAndWaits(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	var ran int32
	task := func() func(context.Context) (any, error) {
		return func(ctx context.Context) (any, error) {
			atomic.AddInt32(&ran, 1)
			select {
			case <-started:
			case <-ctx.Done():
			}
			<-ctx.Done()
			return nil, ctx.Err()
		}
	}
	results := make(chan []Outcome, 1)
	go func() {
		results <- New(Limits{MaxParallel: 1}).Run(ctx, []Task{{ID: "first", Run: func(ctx context.Context) (any, error) {
			atomic.AddInt32(&ran, 1)
			close(started)
			<-ctx.Done()
			return nil, ctx.Err()
		}}, {ID: "second", Run: task()}, {ID: "third", Run: task()}})
	}()
	<-started
	cancel()
	var outcomes []Outcome
	select {
	case outcomes = <-results:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after cancellation")
	}
	if len(outcomes) != 3 {
		t.Fatalf("outcome count = %d, want 3", len(outcomes))
	}
	for index, outcome := range outcomes {
		if !errors.Is(outcome.Err, context.Canceled) {
			t.Fatalf("outcome %d error = %v, want context.Canceled", index, outcome.Err)
		}
	}
	if outcomes[1].Started != (time.Time{}) || outcomes[2].Started != (time.Time{}) {
		t.Fatalf("cancelled tasks were started: %+v", outcomes)
	}
	if atomic.LoadInt32(&ran) != 1 {
		t.Fatalf("ran %d tasks, want only the first", ran)
	}
}
func TestMaxTasksRejectsBeyondLimit(t *testing.T) {
	__ractx := &_raa0abdcd6Ctx{v0: t}
	defer func() {
		value := recover()
		_raa0abdcd6RecoverReturn(value)
	}()
	defer func() {
		_raa0abdcd6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa0abdcd6Ctx struct {
	v0     *testing.T
	v1     int32
	v2     []Task
	v3     int
	v4     []Outcome
	v5     int
	v6     int
	defers []func()
}

func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Step1() {
	__ractx.v2 = make([]Task, 0, 4)
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Init3() {
	__ractx.v3 = 0
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Cond4() bool {
	return __ractx.v3 < 4
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Step6() {
	__ractx.v2 = append(__ractx.v2, Task{ID: string(rune('a' + __ractx.v3)), Run: func(context.Context) (any, error) {
		atomic.AddInt32(&__ractx.v1, 1)
		return "value", nil
	}})
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Loop5() {
	__ractx._raa0abdcd6Step6()
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Post7() {
	__ractx.v3++
}
