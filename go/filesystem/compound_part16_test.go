package filesystem

import (
	"context"
	"strings"
	"testing"
)

func _rafbc89e75RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafbc89e75RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafbc89e75RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafbc89e75Loop)
	if !_rafbc89e75LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafbc89e75LoopMatches(signal _rafbc89e75Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafbc89e75All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafbc89e75Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestAmpersandStillRejectedByManager(t *testing.T) {
	manager, _, _ := newManager(t, nil)
	reply := manager.Run(context.Background(), "echo a & echo b", "")
	if reply.Err == nil || !strings.Contains(reply.Err.Error(), "background") {
		t.Fatalf("a & b error = %v", reply.Err)
	}
}
