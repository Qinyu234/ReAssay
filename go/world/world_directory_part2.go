package world

func (__ractx *_rabc36b8a4Ctx) _rabc36b8a4Then14() {
	__ractx._rabc36b8a4If15()
	{
		__ractx.t2 = __ractx.v5
		panic(_rabc36b8a4Return)
	}
}
func (__ractx *_rabc36b8a4Ctx) _rabc36b8a4If11() {
	__ractx._rabc36b8a4IfInit13()
	if __ractx._rabc36b8a4Cond12() {
		__ractx._rabc36b8a4Then14()
	}
}
func (__ractx *_rabc36b8a4Ctx) execute() {
	{
		deferFn := __ractx.v0.invalidateNames
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rabc36b8a4Step1()
	__ractx._rabc36b8a4If2()
	__ractx._rabc36b8a4If11()
	{
		__ractx.t2 = nil
		panic(_rabc36b8a4Return)
	}
}

var _rabc36b8a4Return = &struct{}{}

type _rabc36b8a4Loop struct {
	id        int
	breakLoop bool
}

func _rabc36b8a4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabc36b8a4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabc36b8a4Return {
		panic(value)
	}
}
func _rabc36b8a4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabc36b8a4RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabc36b8a4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabc36b8a4Loop)
	if !_rabc36b8a4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabc36b8a4LoopMatches(signal _rabc36b8a4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabc36b8a4All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabc36b8a4Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (w *World) RemoveDir(relative string) (result1 error) {
	__ractx := &_ra21a79e7eCtx{v0: w, v1: relative}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra21a79e7eRecoverReturn(value)
	}()
	defer func() {
		_ra21a79e7eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
