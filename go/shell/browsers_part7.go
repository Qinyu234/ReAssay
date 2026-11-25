package shell

import "os"

func _ra1ab17906RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1ab17906RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1ab17906Return {
		panic(value)
	}
}
func _ra1ab17906RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1ab17906RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1ab17906RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1ab17906Loop)
	if !_ra1ab17906LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1ab17906LoopMatches(signal _ra1ab17906Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1ab17906All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1ab17906Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func isFile(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
