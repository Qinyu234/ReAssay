package filesystem

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
)

type _rae1713bLoop struct {
	id        int
	breakLoop bool
}

func _rae1713bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae1713bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae1713bReturn {
		panic(value)
	}
}
func _rae1713bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae1713bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae1713bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae1713bLoop)
	if !_rae1713bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae1713bLoopMatches(signal _rae1713bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae1713bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae1713bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestWholeScriptVetoes(t *testing.T) {
	manager, w, _ := newManager(t, nil)
	if reply := manager.Run(context.Background(), "echo a > a.txt\nls > b.txt", ""); reply.Err == nil {
		t.Fatal("script with an unsupported line ran")
	}
	if exists, _ := w.ExistsFile("a.txt"); exists {
		t.Fatal("earlier line was applied despite the veto")
	}
}
func TestMultilineScript(t *testing.T) {
	manager, _, _ := newManager(t, nil)
	if got := runScript(t, manager, "echo a > a.txt\necho b > b.txt\ncat a.txt b.txt").Output; got != "a\nb\n" {
		t.Fatalf("output = %q", got)
	}
}
func TestConcurrentReadsSeeAllPriorWrites(t *testing.T) {
	manager, _, _ := newManager(t, nil)
	for index := 0; index < 4; index++ {
		runScript(t, manager, fmt.Sprintf("echo %d > f%d.txt", index, index))
	}
	var group sync.WaitGroup
	for reader := 0; reader < 8; reader++ {
		group.Add(1)
		go func() {
			defer group.Done()
			reply := manager.Run(context.Background(), "ls", "")
			if reply.Err != nil {
				t.Errorf("ls: %v", reply.Err)
			}
			if got := strings.Fields(reply.Output); len(got) != 4 {
				t.Errorf("ls saw %d entries: %q", len(got), reply.Output)
			}
		}()
	}
	group.Wait()
}
