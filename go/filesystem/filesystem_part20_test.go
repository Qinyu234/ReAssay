package filesystem

import (
	"context"
	"fmt"
	"reassay/world"
	"sync"
	"testing"
)

func _ra3f29327bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3f29327bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3f29327bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3f29327bLoop)
	if !_ra3f29327bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3f29327bLoopMatches(signal _ra3f29327bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3f29327bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3f29327bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestConcurrentWritesAreTotallyOrdered(t *testing.T) {
	manager, w, chain := newManager(t, nil)
	const writers = 8
	var group sync.WaitGroup
	group.Add(writers)
	for index := 0; index < writers; index++ {
		go func(index int) {
			defer group.Done()
			reply := manager.Run(context.Background(), fmt.Sprintf("echo %d > f%d.txt", index, index), "")
			if reply.Err != nil {
				t.Errorf("writer %d: %v", index, reply.Err)
			}
		}(index)
	}
	group.Wait()
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != writers {
		t.Fatalf("records = %d, want %d", len(records), writers)
	}
	seen := make(map[int64]bool)
	for _, record := range records {
		if seen[record.Seq] {
			t.Fatalf("duplicate seq %d", record.Seq)
		}
		seen[record.Seq] = true
	}
	for index := 0; index < writers; index++ {
		path := fmt.Sprintf("f%d.txt", index)
		if content, err := w.Read(path); err != nil || content != fmt.Sprintf("%d\n", index) {
			t.Fatalf("%s = %q, %v", path, content, err)
		}
	}
}
func TestChainRecordsTheSegmentNotTheWholeLine(t *testing.T) {
	__ractx := &_ra2ea45112Ctx{v0: t}
	defer func() {
		value := recover()
		_ra2ea45112RecoverReturn(value)
	}()
	defer func() {
		_ra2ea45112RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2ea45112Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.Chain
	v3     []world.Record
	v4     error
	v5     []string
	v6     int
	v7     world.Record
	defers []func()
	t9     []world.Record
}

func (__ractx *_ra2ea45112Ctx) _ra2ea45112Step1() {
	__ractx.v1, _, __ractx.v2 = newManager(__ractx.v0, nil)
}
