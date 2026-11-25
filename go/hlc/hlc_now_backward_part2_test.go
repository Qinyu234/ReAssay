package hlc

var _ra2e4a603dReturn = &struct{}{}

type _ra2e4a603dLoop struct {
	id        int
	breakLoop bool
}

func _ra2e4a603dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2e4a603dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2e4a603dReturn {
		panic(value)
	}
}
func _ra2e4a603dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2e4a603dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2e4a603dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2e4a603dLoop)
	if !_ra2e4a603dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2e4a603dLoopMatches(signal _ra2e4a603dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2e4a603dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2e4a603dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
