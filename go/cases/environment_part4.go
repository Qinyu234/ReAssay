package cases

import "sort"

func _ra2c304792RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2c304792Return {
		panic(value)
	}
}
func _ra2c304792RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2c304792RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2c304792RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2c304792Loop)
	if !_ra2c304792LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2c304792LoopMatches(signal _ra2c304792Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2c304792All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2c304792Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func sortedEnv(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	env := make([]string, 0, len(keys))
	for _, key := range keys {
		env = append(env, key+"="+values[key])
	}
	return env
}
