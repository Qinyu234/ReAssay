package kernel

import (
	"fmt"
	"reassay/world"
)

type _raac5d2735Loop struct {
	id        int
	breakLoop bool
}

func _raac5d2735RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raac5d2735RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raac5d2735Return {
		panic(value)
	}
}
func _raac5d2735RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raac5d2735RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raac5d2735RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raac5d2735Loop)
	if !_raac5d2735LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raac5d2735LoopMatches(signal _raac5d2735Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raac5d2735All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raac5d2735Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (k *K) withLock(fn func() error) error {
	return k.chain.WithWriteLock(fn)
}
func describe(ops []world.Op) string {
	if len(ops) == 1 {
		op := ops[0]
		if op.Path != "" {
			return fmt.Sprintf("%s %s", op.Kind, op.Path)
		}
		return string(op.Kind)
	}
	return fmt.Sprintf("%d instructions", len(ops))
}
