package scheduler

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"
)

func TestParallelReadsOverlap(t *testing.T) {
	var started int32
	both := make(chan struct{})
	run := func(label string) func(context.Context) (any, error) {
		return func(ctx context.Context) (any, error) {
			if atomic.AddInt32(&started, 1) == 2 {
				close(both)
			}
			select {
			case <-both:
				return label, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	outcomes := New(Limits{MaxParallel: 2}).Run(ctx, []Task{
		{ID: "read-a", ReadPaths: []string{"a.txt"}, Run: run("a")},
		{ID: "read-b", ReadPaths: []string{"b.txt"}, Run: run("b")},
	})
	if outcomes[0].Err != nil || outcomes[1].Err != nil {
		t.Fatalf("parallel reads did not overlap: %v / %v", outcomes[0].Err, outcomes[1].Err)
	}
	if outcomes[0].Value != "a" || outcomes[1].Value != "b" {
		t.Fatalf("values = %v / %v, want a / b", outcomes[0].Value, outcomes[1].Value)
	}
}

func TestWriteThenReadOrdering(t *testing.T) {
	var written int32
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	outcomes := New(Limits{MaxParallel: 2}).Run(ctx, []Task{
		{ID: "write", WritePaths: []string{"a.txt"}, Run: func(context.Context) (any, error) {
			atomic.StoreInt32(&written, 1)
			return "written", nil
		}},
		{ID: "read", ReadPaths: []string{"a.txt"}, Run: func(context.Context) (any, error) {
			if atomic.LoadInt32(&written) != 1 {
				return nil, errors.New("read started before write completed")
			}
			return "visible", nil
		}},
	})
	if outcomes[0].Err != nil || outcomes[1].Err != nil {
		t.Fatalf("write/read ordering failed: %v / %v", outcomes[0].Err, outcomes[1].Err)
	}
	if outcomes[1].Value != "visible" {
		t.Fatalf("read value = %v, want visible", outcomes[1].Value)
	}
	if outcomes[1].Started.Before(outcomes[0].Ended) {
		t.Fatalf("read started %v before write ended %v", outcomes[1].Started, outcomes[0].Ended)
	}
}

func TestReadThenWriteOrdering(t *testing.T) {
	var read int32
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	outcomes := New(Limits{MaxParallel: 2}).Run(ctx, []Task{
		{ID: "read", ReadPaths: []string{"a.txt"}, Run: func(context.Context) (any, error) {
			atomic.StoreInt32(&read, 1)
			return "read", nil
		}},
		{ID: "write", WritePaths: []string{"a.txt"}, Run: func(context.Context) (any, error) {
			if atomic.LoadInt32(&read) != 1 {
				return nil, errors.New("write started before read completed")
			}
			return "written", nil
		}},
	})
	if outcomes[0].Err != nil || outcomes[1].Err != nil {
		t.Fatalf("read/write ordering failed: %v / %v", outcomes[0].Err, outcomes[1].Err)
	}
	if outcomes[1].Started.Before(outcomes[0].Ended) {
		t.Fatalf("write started %v before read ended %v", outcomes[1].Started, outcomes[0].Ended)
	}
}

func TestWildcardWriteOrdersRead(t *testing.T) {
	var written int32
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	outcomes := New(Limits{MaxParallel: 2}).Run(ctx, []Task{
		{ID: "bash", WritePaths: []string{"*"}, Run: func(context.Context) (any, error) {
			atomic.StoreInt32(&written, 1)
			return "barrier", nil
		}},
		{ID: "read", ReadPaths: []string{"deep/path.txt"}, Run: func(context.Context) (any, error) {
			if atomic.LoadInt32(&written) != 1 {
				return nil, errors.New("read started before the wildcard write completed")
			}
			return "after-barrier", nil
		}},
	})
	if outcomes[0].Err != nil || outcomes[1].Err != nil {
		t.Fatalf("wildcard ordering failed: %v / %v", outcomes[0].Err, outcomes[1].Err)
	}
}

func TestIndependentTasksCompleteOutOfOrderResultsStayOrdered(t *testing.T) {
	firstFinished := make(chan struct{})
	var mu sync.Mutex
	order := make([]string, 0, 2)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	outcomes := New(Limits{MaxParallel: 2}).Run(ctx, []Task{
		{ID: "slow", Run: func(context.Context) (any, error) {
			select {
			case <-firstFinished:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
			mu.Lock()
			order = append(order, "slow")
			mu.Unlock()
			return "slow-value", nil
		}},
		{ID: "fast", Run: func(context.Context) (any, error) {
			mu.Lock()
			order = append(order, "fast")
			mu.Unlock()
			close(firstFinished)
			return "fast-value", nil
		}},
	})
	if outcomes[0].Err != nil || outcomes[1].Err != nil {
		t.Fatalf("independent tasks failed: %v / %v", outcomes[0].Err, outcomes[1].Err)
	}
	if len(order) != 2 || order[0] != "fast" || order[1] != "slow" {
		t.Fatalf("completion order = %v, want [fast slow]", order)
	}
	if outcomes[0].Index != 0 || outcomes[0].Value != "slow-value" {
		t.Fatalf("outcome 0 = %+v, want slow-value at index 0", outcomes[0])
	}
	if outcomes[1].Index != 1 || outcomes[1].Value != "fast-value" {
		t.Fatalf("outcome 1 = %+v, want fast-value at index 1", outcomes[1])
	}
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
		results <- New(Limits{MaxParallel: 2}).Run(ctx, []Task{
			{ID: "a", Run: run("a")},
			{ID: "b", Run: run("b")},
			{ID: "c", Run: run("c")},
		})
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
	outcomes := New(Limits{MaxParallel: 1, TaskTimeout: 30 * time.Millisecond}).Run(context.Background(), []Task{
		{ID: "blocked", Run: func(ctx context.Context) (any, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}},
	})
	if !errors.Is(outcomes[0].Err, context.DeadlineExceeded) {
		t.Fatalf("timeout error = %v, want context.DeadlineExceeded", outcomes[0].Err)
	}
	if outcomes[0].Started.IsZero() || outcomes[0].Ended.IsZero() {
		t.Fatalf("timeout outcome has no timestamps: %+v", outcomes[0])
	}
}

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
		results <- New(Limits{MaxParallel: 1}).Run(ctx, []Task{
			{ID: "first", Run: func(ctx context.Context) (any, error) {
				atomic.AddInt32(&ran, 1)
				close(started)
				<-ctx.Done()
				return nil, ctx.Err()
			}},
			{ID: "second", Run: task()},
			{ID: "third", Run: task()},
		})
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
	var ran int32
	tasks := make([]Task, 0, 4)
	for index := 0; index < 4; index++ {
		tasks = append(tasks, Task{ID: string(rune('a' + index)), Run: func(context.Context) (any, error) {
			atomic.AddInt32(&ran, 1)
			return "value", nil
		}})
	}
	outcomes := New(Limits{MaxParallel: 4, MaxTasks: 2}).Run(context.Background(), tasks)
	if len(outcomes) != 4 {
		t.Fatalf("outcome count = %d, want 4", len(outcomes))
	}
	if atomic.LoadInt32(&ran) != 2 {
		t.Fatalf("ran %d tasks, want 2; tasks beyond MaxTasks must be rejected, not silently dropped", ran)
	}
	for index := 0; index < 2; index++ {
		if outcomes[index].Err != nil {
			t.Fatalf("outcome %d failed: %v", index, outcomes[index].Err)
		}
	}
	for index := 2; index < 4; index++ {
		if !errors.Is(outcomes[index].Err, ErrMaxTasks) {
			t.Fatalf("outcome %d error = %v, want ErrMaxTasks", index, outcomes[index].Err)
		}
		if outcomes[index].Started != (time.Time{}) {
			t.Fatalf("rejected outcome %d was started", index)
		}
	}
}

func TestCapOutputTruncatesOnUTF8Boundary(t *testing.T) {
	text := strings.Repeat("é", 8)
	capped := CapOutput(text, 5)
	if !utf8.ValidString(capped) {
		t.Fatalf("capped output is not valid UTF-8: %q", capped)
	}
	prefix := strings.SplitN(capped, "\n", 2)[0]
	if prefix != strings.Repeat("é", 2) {
		t.Fatalf("prefix = %q, want two complete é characters", prefix)
	}
	if len(prefix) > 5 {
		t.Fatalf("prefix length = %d, want at most 5 bytes", len(prefix))
	}
	if !strings.Contains(capped, "truncated") {
		t.Fatalf("capped output has no truncation note: %q", capped)
	}
	if CapOutput("hello", 5) != "hello" {
		t.Fatal("output at the limit was changed")
	}
	if CapOutput("abcdef", 0) != "abcdef" {
		t.Fatal("max 0 must disable the cap")
	}
}

func TestEngineCapsStringOutput(t *testing.T) {
	outcomes := New(Limits{MaxParallel: 1, MaxOutputBytes: 5}).Run(context.Background(), []Task{
		{ID: "chatty", Run: func(context.Context) (any, error) { return "abcdefgh", nil }},
	})
	text, ok := outcomes[0].Value.(string)
	if !ok {
		t.Fatalf("value = %T, want string", outcomes[0].Value)
	}
	prefix := strings.SplitN(text, "\n", 2)[0]
	if prefix != "abcde" || !strings.Contains(text, "truncated") {
		t.Fatalf("capped value = %q, want abcde plus a truncation note", text)
	}
}
