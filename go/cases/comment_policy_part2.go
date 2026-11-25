package cases

func _raa153ba12RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa153ba12RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa153ba12Return {
		panic(value)
	}
}
func _raa153ba12RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa153ba12RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa153ba12RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa153ba12Loop)
	if !_raa153ba12LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa153ba12LoopMatches(signal _raa153ba12Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa153ba12All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa153ba12Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func hasHan(text string) bool {
	for _, r := range text {
		if isHanRune(r) {
			return true
		}
	}
	return hasHanEscape(text)
}
func isHanRune(r rune) (result1 bool) {
	__ractx := &_raa7396654Ctx{v0: r}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raa7396654RecoverReturn(value)
	}()
	defer func() {
		_raa7396654RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa7396654Ctx struct {
	v0     rune
	t1     bool
	defers []func()
}

func (__ractx *_raa7396654Ctx) _raa7396654Case2() bool {
	return __ractx.v0 >= '\u3400' && __ractx.v0 <= '\u4dbf'
}
func (__ractx *_raa7396654Ctx) _raa7396654CaseBody3() {
	{
		__ractx.t1 = true
		panic(_raa7396654Return)
	}
}
func (__ractx *_raa7396654Ctx) _raa7396654Case4() bool {
	return __ractx.v0 >= '\u4e00' && __ractx.v0 <= '\u9fff'
}
func (__ractx *_raa7396654Ctx) _raa7396654CaseBody5() {
	{
		__ractx.t1 = true
		panic(_raa7396654Return)
	}
}
