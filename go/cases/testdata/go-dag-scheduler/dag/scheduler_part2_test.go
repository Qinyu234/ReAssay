package dag

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestExecuteCancelsDownstreamTasks(t *testing.T) {
	graph := NewGraph()
	for _, name := range []string{"root", "middle", "leaf"} {
		if err := graph.AddNode(name); err != nil {
			t.Fatal(err)
		}
	}
	if err := graph.AddEdge("middle", "root"); err != nil {
		t.Fatal(err)
	}
	if err := graph.AddEdge("leaf", "middle"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	var downstream atomic.Int32
	finished := make(chan error, 1)
	go func() {
		_, err := Execute(ctx, graph, 2, func(taskCtx context.Context, name string) (any, error) {
			if name != "root" {
				downstream.Add(1)
				return name, nil
			}
			close(started)
			<-taskCtx.Done()
			return nil, taskCtx.Err()
		})
		finished <- err
	}()
	<-started
	cancel()
	select {
	case err := <-finished:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("scheduler did not stop after cancellation")
	}
	if got := downstream.Load(); got != 0 {
		t.Fatalf("ran %d downstream tasks after cancellation", got)
	}
}
func TestExecuteReturnsTaskFailure(t *testing.T) {
	failure := errors.New("task failed")
	graph := diamond()
	results, err := Execute(context.Background(), graph, 1, func(_ context.Context, name string) (any, error) {
		if name == "left" {
			return nil, failure
		}
		return name, nil
	})
	if !errors.Is(err, failure) || results != nil {
		t.Fatalf("expected task failure, got results=%v err=%v", results, err)
	}
}
func TestExecuteRejectsInvalidArguments(t *testing.T) {
	if _, err := Execute(context.Background(), nil, 1, func(context.Context, string) (any, error) {
		return nil, nil
	}); err == nil {
		t.Fatal("nil graph was accepted")
	}
	if _, err := Execute(context.Background(), NewGraph(), 0, func(context.Context, string) (any, error) {
		return nil, nil
	}); err == nil {
		t.Fatal("zero concurrency was accepted")
	}
	if _, err := Execute(context.Background(), NewGraph(), 1, nil); err == nil {
		t.Fatal("nil task was accepted")
	}
}
func TestExecuteParallelRuns(t *testing.T) {
	var workers sync.WaitGroup
	failures := make(chan error, 16)
	for run := 0; run < 16; run++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			results, err := Execute(context.Background(), diamond(), 4, func(_ context.Context, name string) (any, error) {
				return name, nil
			})
			if err != nil {
				failures <- err
				return
			}
			if len(results) != 4 {
				failures <- fmt.Errorf("got %d results", len(results))
			}
		}()
	}
	workers.Wait()
	close(failures)
	for err := range failures {
		t.Error(err)
	}
}
