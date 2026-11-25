package hlc

import (
	"sort"
	"sync"
	"testing"
	"time"
)

func TestConcurrentNowUnique(t *testing.T) {
	const (
		goroutines   = 16
		perGoroutine = 500
		total        = goroutines * perGoroutine
	)
	c, err := New("node-c", "")
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	c.now = func() time.Time { return time.UnixMilli(1_700_000_000_000) }

	stamps := make(chan Stamp, total)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < perGoroutine; i++ {
				stamps <- c.Now()
			}
		}()
	}
	close(start)
	wg.Wait()
	close(stamps)

	all := make([]Stamp, 0, total)
	seen := make(map[Stamp]struct{}, total)
	for s := range stamps {
		if _, dup := seen[s]; dup {
			t.Fatalf("duplicate stamp: %v", s)
		}
		seen[s] = struct{}{}
		all = append(all, s)
	}
	if len(all) != total {
		t.Fatalf("received %d stamps, want %d", len(all), total)
	}

	sort.Slice(all, func(i, j int) bool { return Compare(all[i], all[j]) < 0 })
	for i := 1; i < len(all); i++ {
		if Compare(all[i-1], all[i]) >= 0 {
			t.Fatalf("after concurrent sorting, item %d/%d is not strictly increasing: %v >= %v", i-1, i, all[i-1], all[i])
		}
	}
	if all[0].Counter != 0 || all[len(all)-1].Counter != total-1 {
		t.Fatalf("Counter range = [%d,%d], want [0,%d]", all[0].Counter, all[len(all)-1].Counter, total-1)
	}
}
