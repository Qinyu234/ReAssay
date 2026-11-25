package store

func (__ractx *_ra5c93bbf3Ctx) execute() {
	__ractx._ra5c93bbf3If1()
	__ractx._ra5c93bbf3Step4()
	__ractx._ra5c93bbf3Step5()
	__ractx._ra5c93bbf3Range6()
	__ractx._ra5c93bbf3Step18()
	__ractx._ra5c93bbf3Step19()
	__ractx._ra5c93bbf3If20()
	__ractx._ra5c93bbf3Step23()
	{
		deferFn := func() {
			if !__ractx.v11 {
				__ractx.v9.Rollback()
			}
		}
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra5c93bbf3If24()
	{
		__ractx.v14 = *new(int)
	}
	__ractx._ra5c93bbf3If31()
	__ractx._ra5c93bbf3If35()
	{
		__ractx.v16 = *new(int64)
	}
	__ractx._ra5c93bbf3If38()
	__ractx._ra5c93bbf3Range42()
	__ractx._ra5c93bbf3Step54()
	__ractx._ra5c93bbf3If55()
	__ractx._ra5c93bbf3If58()
	__ractx._ra5c93bbf3If62()
	__ractx._ra5c93bbf3Step66()
	__ractx._ra5c93bbf3Step67()
	{
		__ractx.t3 = nil
		panic(_ra5c93bbf3Return)
	}
}

var _ra5c93bbf3Return = &struct{}{}

type _ra5c93bbf3Loop struct {
	id        int
	breakLoop bool
}

func _ra5c93bbf3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5c93bbf3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5c93bbf3Return {
		panic(value)
	}
}
func _ra5c93bbf3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5c93bbf3RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5c93bbf3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5c93bbf3Loop)
	if !_ra5c93bbf3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5c93bbf3LoopMatches(signal _ra5c93bbf3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5c93bbf3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5c93bbf3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
