package store

func (__ractx *_ra2d91bb40Ctx) execute() {
	__ractx._ra2d91bb40Step1()
	__ractx._ra2d91bb40Step2()
	__ractx._ra2d91bb40Step3()
	__ractx._ra2d91bb40If4()
	__ractx._ra2d91bb40Step8()
	__ractx._ra2d91bb40If9()
	__ractx._ra2d91bb40If13()
	__ractx._ra2d91bb40If18()
	__ractx._ra2d91bb40Step23()
	{
		deferFn := __ractx.v2.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra2d91bb40Step24()
	__ractx._ra2d91bb40If25()
	__ractx._ra2d91bb40If29()
	__ractx._ra2d91bb40Step33()
	__ractx._ra2d91bb40If34()
	{
		__ractx.v10 = *new(string)
	}
	__ractx._ra2d91bb40If38()
	__ractx._ra2d91bb40Range43()
	{
		__ractx.v13 = *new(Event)
	}
	__ractx._ra2d91bb40If50()
	__ractx._ra2d91bb40If55()
	__ractx._ra2d91bb40Step59()
	__ractx._ra2d91bb40If60()
	__ractx._ra2d91bb40Range64()
}

var _ra2d91bb40Return = &struct{}{}

type _ra2d91bb40Loop struct {
	id        int
	breakLoop bool
}

func _ra2d91bb40RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2d91bb40RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2d91bb40Return {
		panic(value)
	}
}
func _ra2d91bb40RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2d91bb40RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2d91bb40RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2d91bb40Loop)
	if !_ra2d91bb40LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2d91bb40LoopMatches(signal _ra2d91bb40Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2d91bb40All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2d91bb40Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
