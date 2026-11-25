package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func _ra2ea45112RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2ea45112RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2ea45112Return {
		panic(value)
	}
}
func _ra2ea45112RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2ea45112RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2ea45112RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2ea45112Loop)
	if !_ra2ea45112LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2ea45112LoopMatches(signal _ra2ea45112Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2ea45112All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2ea45112Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func readFile(t *testing.T, w *world.World, path string) string {
	t.Helper()
	content, err := w.Read(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return content
}
func TestEchoRedirect(t *testing.T) {
	manager, w, _ := newManager(t, nil)
	runScript(t, manager, "echo hi > a.txt")
	if got := readFile(t, w, "a.txt"); got != "hi\n" {
		t.Fatalf("content = %q", got)
	}
	runScript(t, manager, "echo hi >> a.txt")
	if got := readFile(t, w, "a.txt"); got != "hi\nhi\n" {
		t.Fatalf("content = %q", got)
	}
}
func TestEchoNoNewline(t *testing.T) {
	manager, w, _ := newManager(t, nil)
	runScript(t, manager, "echo -n hi > a.txt")
	if got := readFile(t, w, "a.txt"); got != "hi" {
		t.Fatalf("content = %q", got)
	}
}
func TestAppendToMissingFileFails(t *testing.T) {
	manager, _, _ := newManager(t, nil)
	if reply := manager.Run(context.Background(), "echo hi >> a.txt", ""); reply.Err == nil {
		t.Fatal("append to a missing file succeeded")
	}
}
func TestTouchExistingFileIsNoop(t *testing.T) {
	__ractx := &_ra8bbd4c1fCtx{v0: t}
	defer func() {
		value := recover()
		_ra8bbd4c1fRecoverReturn(value)
	}()
	defer func() {
		_ra8bbd4c1fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
