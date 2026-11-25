package world

func _racc84ba97RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _racc84ba97RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _racc84ba97Return {
		panic(value)
	}
}
func _racc84ba97RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _racc84ba97RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _racc84ba97RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_racc84ba97Loop)
	if !_racc84ba97LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _racc84ba97LoopMatches(signal _racc84ba97Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _racc84ba97All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _racc84ba97Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (w *World) Root() string {
	return w.root
}
func (w *World) State() string {
	return w.state
}
