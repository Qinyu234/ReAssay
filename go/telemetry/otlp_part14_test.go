package telemetry

func (__ractx *_ra500ab9bdCtx) execute() {
	__ractx._ra500ab9bdStep1()
	__ractx._ra500ab9bdStep2()
	__ractx._ra500ab9bdStep3()
	__ractx._ra500ab9bdStep4()
	__ractx._ra500ab9bdStep5()
	__ractx._ra500ab9bdStep6()
	__ractx._ra500ab9bdStep7()
	__ractx._ra500ab9bdIf8()
	__ractx._ra500ab9bdIf12()
	__ractx._ra500ab9bdIf17()
	__ractx._ra500ab9bdStep22()
	__ractx._ra500ab9bdStep23()
	__ractx._ra500ab9bdStep24()
	__ractx._ra500ab9bdStep25()
	__ractx._ra500ab9bdStep26()
	__ractx._ra500ab9bdStep27()
	__ractx._ra500ab9bdIf28()
	__ractx._ra500ab9bdStep33()
	__ractx._ra500ab9bdIf34()
	__ractx._ra500ab9bdIf38()
	__ractx._ra500ab9bdStep43()
	__ractx._ra500ab9bdIf44()
	__ractx._ra500ab9bdStep48()
	__ractx._ra500ab9bdIf49()
	__ractx._ra500ab9bdIf54()
	__ractx._ra500ab9bdIf59()
	__ractx._ra500ab9bdStep64()
	__ractx._ra500ab9bdIf65()
	__ractx._ra500ab9bdStep70()
	__ractx._ra500ab9bdIf71()
	__ractx._ra500ab9bdStep75()
	__ractx._ra500ab9bdIf76()
	__ractx._ra500ab9bdStep80()
	__ractx._ra500ab9bdIf81()
	__ractx._ra500ab9bdIf85()
	__ractx._ra500ab9bdIf89()
	__ractx._ra500ab9bdIf93()
	__ractx._ra500ab9bdIf98()
	__ractx._ra500ab9bdIf103()
	__ractx._ra500ab9bdIf108()
	__ractx._ra500ab9bdIf113()
	__ractx._ra500ab9bdIf118()
	__ractx._ra500ab9bdStep123()
	__ractx._ra500ab9bdIf124()
	{
		__ractx.v32 = *new(map[string]int)
	}
	__ractx._ra500ab9bdIf128()
	__ractx._ra500ab9bdStep133()
	__ractx._ra500ab9bdRange134()
	__ractx._ra500ab9bdIf141()
	__ractx._ra500ab9bdIf146()
	__ractx._ra500ab9bdIf150()
	__ractx._ra500ab9bdIf154()
}

var _ra500ab9bdReturn = &struct{}{}

type _ra500ab9bdLoop struct {
	id        int
	breakLoop bool
}

func _ra500ab9bdRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra500ab9bdRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra500ab9bdReturn {
		panic(value)
	}
}
func _ra500ab9bdRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra500ab9bdRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra500ab9bdRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra500ab9bdLoop)
	if !_ra500ab9bdLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra500ab9bdLoopMatches(signal _ra500ab9bdLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
