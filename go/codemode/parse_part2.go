package codemode

import "reassay/bash"

func _ra5a46ecb8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5a46ecb8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5a46ecb8Return {
		panic(value)
	}
}
func _ra5a46ecb8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5a46ecb8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5a46ecb8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5a46ecb8Loop)
	if !_ra5a46ecb8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5a46ecb8LoopMatches(signal _ra5a46ecb8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5a46ecb8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5a46ecb8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (p *Program) verify(script *bash.Script) error {
	if err := verifyStages(p.stages, script); err != nil {
		return err
	}
	return verifyDigest(p)
}
