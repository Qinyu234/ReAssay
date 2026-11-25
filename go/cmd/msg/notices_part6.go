package main

func (__ractx *_ra2dbd8c62Ctx) _ra2dbd8c62Cond12() bool {
	return validMountName(__ractx.v3)
}
func (__ractx *_ra2dbd8c62Ctx) _ra2dbd8c62Then13() {
	{
		__ractx.t0 = __ractx.v3
		panic(_ra2dbd8c62Return)
	}
}
func (__ractx *_ra2dbd8c62Ctx) _ra2dbd8c62If11() {
	if __ractx._ra2dbd8c62Cond12() {
		__ractx._ra2dbd8c62Then13()
	}
}
func (__ractx *_ra2dbd8c62Ctx) _ra2dbd8c62Then4() {
	__ractx._ra2dbd8c62Step5()
	__ractx._ra2dbd8c62If6()
	__ractx._ra2dbd8c62If11()
}
func (__ractx *_ra2dbd8c62Ctx) _ra2dbd8c62If1() {
	__ractx._ra2dbd8c62IfInit3()
	if __ractx._ra2dbd8c62Cond2() {
		__ractx._ra2dbd8c62Then4()
	}
}
func (__ractx *_ra2dbd8c62Ctx) execute() {
	__ractx._ra2dbd8c62If1()
	{
		__ractx.t0 = "me"
		panic(_ra2dbd8c62Return)
	}
}

var _ra2dbd8c62Return = &struct{}{}

type _ra2dbd8c62Loop struct {
	id        int
	breakLoop bool
}

func _ra2dbd8c62RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2dbd8c62RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2dbd8c62Return {
		panic(value)
	}
}
func _ra2dbd8c62RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2dbd8c62RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2dbd8c62RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2dbd8c62Loop)
	if !_ra2dbd8c62LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2dbd8c62LoopMatches(signal _ra2dbd8c62Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2dbd8c62All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2dbd8c62Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
