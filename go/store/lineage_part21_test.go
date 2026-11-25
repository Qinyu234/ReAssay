package store

func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step65() {
	__ractx.v16, __ractx.v3 = __ractx.v8.List()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Cond67() bool {
	return __ractx.v3 != nil
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step69() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Then68() {
	__ractx._racff9f2f7Step69()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7If66() {
	if __ractx._racff9f2f7Cond67() {
		__ractx._racff9f2f7Then68()
	}
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Cond71() bool {
	return len(__ractx.v16) != 2
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step73() {
	__ractx.v0.Fatalf("List after adding a child to the legacy database = %d sessions, want 2", len(__ractx.v16))
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Then72() {
	__ractx._racff9f2f7Step73()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7If70() {
	if __ractx._racff9f2f7Cond71() {
		__ractx._racff9f2f7Then72()
	}
}
func (__ractx *_racff9f2f7Ctx) execute() {
	__ractx._racff9f2f7Step1()
	__ractx._racff9f2f7Step2()
	__ractx._racff9f2f7If3()
	__ractx._racff9f2f7Step7()
	__ractx._racff9f2f7Range8()
	__ractx._racff9f2f7If17()
	__ractx._racff9f2f7Step22()
	__ractx._racff9f2f7If23()
	{
		deferFn := __ractx.v8.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._racff9f2f7Step27()
	__ractx._racff9f2f7If28()
	__ractx._racff9f2f7Step32()
	__ractx._racff9f2f7If33()
	__ractx._racff9f2f7If37()
	__ractx._racff9f2f7If41()
	__ractx._racff9f2f7Step45()
	__ractx._racff9f2f7If46()
	__ractx._racff9f2f7Step50()
	__ractx._racff9f2f7If51()
	__ractx._racff9f2f7Step56()
	__ractx._racff9f2f7If57()
	__ractx._racff9f2f7If61()
	__ractx._racff9f2f7Step65()
	__ractx._racff9f2f7If66()
	__ractx._racff9f2f7If70()
}

var _racff9f2f7Return = &struct{}{}

type _racff9f2f7Loop struct {
	id        int
	breakLoop bool
}

func _racff9f2f7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _racff9f2f7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _racff9f2f7Return {
		panic(value)
	}
}
func _racff9f2f7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _racff9f2f7RecoverLoop(id, recover())
	}()
	fn()
	return
}
