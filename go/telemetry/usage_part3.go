package telemetry

import "strconv"

type _rab6c1ee15Loop struct {
	id        int
	breakLoop bool
}

func _rab6c1ee15RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab6c1ee15RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab6c1ee15Return {
		panic(value)
	}
}
func _rab6c1ee15RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab6c1ee15RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab6c1ee15RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab6c1ee15Loop)
	if !_rab6c1ee15LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab6c1ee15LoopMatches(signal _rab6c1ee15Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab6c1ee15All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab6c1ee15Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func attributeInt(text string) (int, bool) {
	if text == "" {
		return 0, false
	}
	value, err := strconv.Atoi(text)
	if err != nil {
		return 0, false
	}
	return value, true
}
func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
