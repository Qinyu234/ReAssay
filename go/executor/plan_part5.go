package executor

func (__ractx *_ra13f44d29Ctx) execute() {
	{
		__ractx.v5 = *new(struct {
			Path string `json:"path"`
		})
	}
	__ractx._ra13f44d29If1()
	__ractx._ra13f44d29If5()
	__ractx._ra13f44d29If8()
	__ractx._ra13f44d29Step23()
	__ractx._ra13f44d29Step24()
	__ractx._ra13f44d29Step25()
	__ractx._ra13f44d29If26()
	{
		__ractx.t4 = *__ractx.v0
		panic(_ra13f44d29Return)
	}
}

var _ra13f44d29Return = &struct{}{}

type _ra13f44d29Loop struct {
	id        int
	breakLoop bool
}

func _ra13f44d29RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra13f44d29RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra13f44d29Return {
		panic(value)
	}
}
func _ra13f44d29RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra13f44d29RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra13f44d29RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra13f44d29Loop)
	if !_ra13f44d29LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra13f44d29LoopMatches(signal _ra13f44d29Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra13f44d29All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra13f44d29Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
