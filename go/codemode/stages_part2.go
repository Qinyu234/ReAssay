package codemode

import "reassay/bash"

type _ra6a73bfbaLoop struct {
	id        int
	breakLoop bool
}

func _ra6a73bfbaRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6a73bfbaRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6a73bfbaReturn {
		panic(value)
	}
}
func _ra6a73bfbaRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6a73bfbaRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6a73bfbaRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6a73bfbaLoop)
	if !_ra6a73bfbaLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6a73bfbaLoopMatches(signal _ra6a73bfbaLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6a73bfbaAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6a73bfbaAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func compileStage(userID string, index int, atom bash.Atom) (Stage, error) {
	if err := validateAtom(atom); err != nil {
		return Stage{}, err
	}
	stage := Stage{Index: index + 1, Line: atom.Line, Source: atom.Text,
		Operator: atom.Op.String(), UserID: userID, Writes: atom.Write()}
	for _, op := range atom.Effects() {
		stage.Effects = append(stage.Effects, Effect{Kind: op.Kind, Path: op.Path, Src: op.Src, Dst: op.Dst})
	}
	return stage, nil
}
