package telemetry

func (__ractx *_radf0df408Ctx) _radf0df408If52() {
	__ractx._radf0df408IfInit54()
	if __ractx._radf0df408Cond53() {
		__ractx._radf0df408Then55()
	}
}
func (__ractx *_radf0df408Ctx) _radf0df408Cond58() bool {
	return __ractx.v18 != `{"tool":"bash"}`
}
func (__ractx *_radf0df408Ctx) _radf0df408IfInit59() {
	__ractx.v18 = otlpAttributeText(__ractx.v0, __ractx.v13, "langfuse.observation.input")
}
func (__ractx *_radf0df408Ctx) _radf0df408Step61() {
	__ractx.v0.Fatalf("langfuse.observation.input = %q", __ractx.v18)
}
func (__ractx *_radf0df408Ctx) _radf0df408Then60() {
	__ractx._radf0df408Step61()
}
func (__ractx *_radf0df408Ctx) _radf0df408If57() {
	__ractx._radf0df408IfInit59()
	if __ractx._radf0df408Cond58() {
		__ractx._radf0df408Then60()
	}
}
func (__ractx *_radf0df408Ctx) _radf0df408Cond63() bool {
	return len(__ractx.v19) != 1
}
func (__ractx *_radf0df408Ctx) _radf0df408IfInit64() {
	__ractx.v19 = recordsByName(__ractx.v0, __ractx.v3.Path())
}
func (__ractx *_radf0df408Ctx) _radf0df408Step66() {
	__ractx.v0.Fatalf("local JSONL line count = %d, want 1", len(__ractx.v19))
}
func (__ractx *_radf0df408Ctx) _radf0df408Then65() {
	__ractx._radf0df408Step66()
}
func (__ractx *_radf0df408Ctx) _radf0df408If62() {
	__ractx._radf0df408IfInit64()
	if __ractx._radf0df408Cond63() {
		__ractx._radf0df408Then65()
	}
}
func (__ractx *_radf0df408Ctx) execute() {
	__ractx._radf0df408Step1()
	__ractx._radf0df408Step2()
	__ractx._radf0df408Step3()
	__ractx._radf0df408Step4()
	__ractx._radf0df408If5()
	__ractx._radf0df408If9()
	__ractx._radf0df408Step14()
	__ractx._radf0df408Step15()
	__ractx._radf0df408If16()
	__ractx._radf0df408Step21()
	__ractx._radf0df408If22()
	__ractx._radf0df408If26()
	__ractx._radf0df408If31()
	__ractx._radf0df408Step36()
	__ractx._radf0df408Step37()
	__ractx._radf0df408If38()
	__ractx._radf0df408If42()
	__ractx._radf0df408If47()
	__ractx._radf0df408If52()
	__ractx._radf0df408If57()
	__ractx._radf0df408If62()
}

var _radf0df408Return = &struct{}{}

type _radf0df408Loop struct {
	id        int
	breakLoop bool
}

func _radf0df408RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _radf0df408RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _radf0df408Return {
		panic(value)
	}
}
func _radf0df408RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _radf0df408RecoverLoop(id, recover())
	}()
	fn()
	return
}
