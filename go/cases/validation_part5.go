package cases

func _ra540dfc14RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra540dfc14Return {
		panic(value)
	}
}
func _ra540dfc14RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra540dfc14RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra540dfc14RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra540dfc14Loop)
	if !_ra540dfc14LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra540dfc14LoopMatches(signal _ra540dfc14Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra540dfc14All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra540dfc14Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
