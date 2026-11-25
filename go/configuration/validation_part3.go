package configuration

func (__ractx *_ra30a67e37Ctx) _ra30a67e37If7() {
	if __ractx._ra30a67e37Cond8() {
		__ractx._ra30a67e37Then9()
	}
}
func (__ractx *_ra30a67e37Ctx) _ra30a67e37Loop6() {
	__ractx._ra30a67e37If7()
}
func (__ractx *_ra30a67e37Ctx) _ra30a67e37Range4() {
	__ractx._ra30a67e37RangeValue5()
	for _, __ractx.v3 = range __ractx.t5 {
		if _ra30a67e37RunLoop(1, func() {
			__ractx._ra30a67e37Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_ra30a67e37Ctx) execute() {
	__ractx._ra30a67e37If1()
	__ractx._ra30a67e37Range4()
	{
		__ractx.t2 = nil
		panic(_ra30a67e37Return)
	}
}

var _ra30a67e37Return = &struct{}{}

type _ra30a67e37Loop struct {
	id        int
	breakLoop bool
}

func _ra30a67e37RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra30a67e37RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra30a67e37Return {
		panic(value)
	}
}
func _ra30a67e37RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra30a67e37RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra30a67e37RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra30a67e37Loop)
	if !_ra30a67e37LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra30a67e37LoopMatches(signal _ra30a67e37Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra30a67e37All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra30a67e37Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func normalizeRevision(content *Revision) {
	instructions := make([]string, len(content.Instructions))
	copy(instructions, content.Instructions)
	components := make([]Component, len(content.Components))
	copy(components, content.Components)
	content.Instructions = instructions
	content.Components = components
}
