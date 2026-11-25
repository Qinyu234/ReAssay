package world

func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1If31() {
	if __ractx._ra6a1ba2f1Cond32() {
		__ractx._ra6a1ba2f1Then33()
	}
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Step35() {
	__ractx.v19, __ractx.v15 = __ractx.v18.digest()
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Cond37() bool {
	return __ractx.v15 != nil
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Then38() {
	{
		__ractx.t8, __ractx.t9 = Record{}, __ractx.v15
		panic(_ra6a1ba2f1Return)
	}
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1If36() {
	if __ractx._ra6a1ba2f1Cond37() {
		__ractx._ra6a1ba2f1Then38()
	}
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Step39() {
	__ractx.v18.Hash = __ractx.v19
}
func (__ractx *_ra6a1ba2f1Ctx) execute() {
	__ractx._ra6a1ba2f1If1()
	__ractx._ra6a1ba2f1Step4()
	__ractx._ra6a1ba2f1If5()
	__ractx._ra6a1ba2f1If13()
	__ractx._ra6a1ba2f1Step17()
	__ractx._ra6a1ba2f1If18()
	__ractx._ra6a1ba2f1If21()
	__ractx._ra6a1ba2f1Step25()
	__ractx._ra6a1ba2f1If26()
	__ractx._ra6a1ba2f1Step30()
	__ractx._ra6a1ba2f1If31()
	__ractx._ra6a1ba2f1Step35()
	__ractx._ra6a1ba2f1If36()
	__ractx._ra6a1ba2f1Step39()
	{
		__ractx.t8, __ractx.t9 = __ractx.v18, nil
		panic(_ra6a1ba2f1Return)
	}
}

var _ra6a1ba2f1Return = &struct{}{}

type _ra6a1ba2f1Loop struct {
	id        int
	breakLoop bool
}

func _ra6a1ba2f1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6a1ba2f1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6a1ba2f1Return {
		panic(value)
	}
}
func _ra6a1ba2f1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6a1ba2f1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6a1ba2f1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6a1ba2f1Loop)
	if !_ra6a1ba2f1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6a1ba2f1LoopMatches(signal _ra6a1ba2f1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6a1ba2f1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
