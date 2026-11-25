package modelserver_test

func (__ractx *_ra480c2f33Ctx) _ra480c2f33IfInit30() {
	__ractx.v11 = __ractx.v2.MaxConcurrent()
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step32() {
	__ractx.v0.Fatalf("maximum vendor concurrency = %d, want 1", __ractx.v11)
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Then31() {
	__ractx._ra480c2f33Step32()
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33If28() {
	__ractx._ra480c2f33IfInit30()
	if __ractx._ra480c2f33Cond29() {
		__ractx._ra480c2f33Then31()
	}
}
func (__ractx *_ra480c2f33Ctx) execute() {
	__ractx._ra480c2f33Step1()
	__ractx._ra480c2f33Step2()
	__ractx._ra480c2f33Step3()
	__ractx._ra480c2f33Step4()
	__ractx._ra480c2f33Step5()
	__ractx._ra480c2f33Step6()
	__ractx._ra480c2f33Step7()
	__ractx._ra480c2f33Step8()
	__ractx._ra480c2f33Step9()
	__ractx._ra480c2f33Step10()
	__ractx._ra480c2f33For11()
	__ractx._ra480c2f33If15()
	__ractx._ra480c2f33Step19()
	__ractx._ra480c2f33Step20()
	__ractx._ra480c2f33Step21()
	__ractx._ra480c2f33If22()
	__ractx._ra480c2f33Step27()
	__ractx._ra480c2f33If28()
}

var _ra480c2f33Return = &struct{}{}

type _ra480c2f33Loop struct {
	id        int
	breakLoop bool
}

func _ra480c2f33RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra480c2f33RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra480c2f33Return {
		panic(value)
	}
}
func _ra480c2f33RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra480c2f33RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra480c2f33RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra480c2f33Loop)
	if !_ra480c2f33LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra480c2f33LoopMatches(signal _ra480c2f33Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra480c2f33All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra480c2f33Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
