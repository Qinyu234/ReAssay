package persona

type _ra2603720eLoop struct {
	id        int
	breakLoop bool
}

func _ra2603720eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2603720eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2603720eReturn {
		panic(value)
	}
}
func _ra2603720eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2603720eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2603720eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2603720eLoop)
	if !_ra2603720eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2603720eLoopMatches(signal _ra2603720eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2603720eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2603720eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func validID(id string) bool {
	return idPattern.MatchString(id)
}
