package world

func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Step64() {
	__ractx.v0.Fatalf("Rename exact case: %v", __ractx.v14)
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Then63() {
	__ractx._ra5ca5afa3Step64()
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3If60() {
	__ractx._ra5ca5afa3IfInit62()
	if __ractx._ra5ca5afa3Cond61() {
		__ractx._ra5ca5afa3Then63()
	}
}
func (__ractx *_ra5ca5afa3Ctx) execute() {
	__ractx._ra5ca5afa3Step1()
	__ractx._ra5ca5afa3If2()
	__ractx._ra5ca5afa3If6()
	__ractx._ra5ca5afa3If11()
	__ractx._ra5ca5afa3If16()
	__ractx._ra5ca5afa3If21()
	__ractx._ra5ca5afa3If26()
	__ractx._ra5ca5afa3If31()
	__ractx._ra5ca5afa3If36()
	__ractx._ra5ca5afa3If41()
	__ractx._ra5ca5afa3If45()
	__ractx._ra5ca5afa3If50()
	__ractx._ra5ca5afa3If55()
	__ractx._ra5ca5afa3If60()
}

var _ra5ca5afa3Return = &struct{}{}

type _ra5ca5afa3Loop struct {
	id        int
	breakLoop bool
}

func _ra5ca5afa3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5ca5afa3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5ca5afa3Return {
		panic(value)
	}
}
func _ra5ca5afa3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5ca5afa3RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5ca5afa3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5ca5afa3Loop)
	if !_ra5ca5afa3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5ca5afa3LoopMatches(signal _ra5ca5afa3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5ca5afa3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5ca5afa3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
