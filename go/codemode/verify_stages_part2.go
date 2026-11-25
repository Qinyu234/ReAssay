package codemode

import (
	"fmt"
	"reassay/bash"
)

func _rae67c4f09RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae67c4f09Return {
		panic(value)
	}
}
func _rae67c4f09RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae67c4f09RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae67c4f09RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae67c4f09Loop)
	if !_rae67c4f09LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae67c4f09LoopMatches(signal _rae67c4f09Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae67c4f09All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae67c4f09Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func verifyStage(stage Stage, atom bash.Atom) error {
	if !sameText(stage, atom) || !sameControl(stage, atom) {
		return fmt.Errorf("codemode: stage %d is inconsistent", stage.Index)
	}
	return nil
}
func sameText(stage Stage, atom bash.Atom) bool {
	return atom.Text == stage.Source && atom.Line == stage.Line
}
func sameControl(stage Stage, atom bash.Atom) bool {
	return atom.Op.String() == stage.Operator && atom.Write() == stage.Writes
}
