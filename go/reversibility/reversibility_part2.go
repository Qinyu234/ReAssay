package reversibility

var _ra313b95b7Return = &struct{}{}

type _ra313b95b7Loop struct {
	id        int
	breakLoop bool
}

func _ra313b95b7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra313b95b7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra313b95b7Return {
		panic(value)
	}
}
func _ra313b95b7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra313b95b7RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra313b95b7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra313b95b7Loop)
	if !_ra313b95b7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra313b95b7LoopMatches(signal _ra313b95b7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra313b95b7All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra313b95b7Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}

type Plan struct {
	Class           Class
	NeedsCheckpoint bool
	Residuals       []string
	Reason          string
}
