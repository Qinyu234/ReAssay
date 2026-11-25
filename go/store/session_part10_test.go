package store

func (__ractx *_ra3705eda2Ctx) _ra3705eda2If38() {
	__ractx._ra3705eda2IfInit40()
	if __ractx._ra3705eda2Cond39() {
		__ractx._ra3705eda2Then41()
	}
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Step43() {
	__ractx.v6, __ractx.v3 = __ractx.v1.Load(__ractx.v2.ID())
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Cond45() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Step47() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Then46() {
	__ractx._ra3705eda2Step47()
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2If44() {
	if __ractx._ra3705eda2Cond45() {
		__ractx._ra3705eda2Then46()
	}
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Cond49() bool {
	return len(__ractx.v6.Events) != 1
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Step51() {
	__ractx.v0.Fatalf("the second Kill appended events: %d", len(__ractx.v6.Events))
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Then50() {
	__ractx._ra3705eda2Step51()
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2If48() {
	if __ractx._ra3705eda2Cond49() {
		__ractx._ra3705eda2Then50()
	}
}
func (__ractx *_ra3705eda2Ctx) execute() {
	__ractx._ra3705eda2Step1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra3705eda2Step2()
	__ractx._ra3705eda2If3()
	__ractx._ra3705eda2If7()
	__ractx._ra3705eda2If11()
	__ractx._ra3705eda2If16()
	__ractx._ra3705eda2If20()
	__ractx._ra3705eda2Step24()
	__ractx._ra3705eda2If25()
	__ractx._ra3705eda2Step29()
	__ractx._ra3705eda2If30()
	__ractx._ra3705eda2If34()
	__ractx._ra3705eda2If38()
	__ractx._ra3705eda2Step43()
	__ractx._ra3705eda2If44()
	__ractx._ra3705eda2If48()
}

var _ra3705eda2Return = &struct{}{}

type _ra3705eda2Loop struct {
	id        int
	breakLoop bool
}

func _ra3705eda2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3705eda2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3705eda2Return {
		panic(value)
	}
}
func _ra3705eda2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3705eda2RecoverLoop(id, recover())
	}()
	fn()
	return
}
