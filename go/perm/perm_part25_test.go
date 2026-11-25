package perm

func (__ractx *_raed50e717Ctx) _raed50e717Then30() {
	__ractx._raed50e717Step31()
}
func (__ractx *_raed50e717Ctx) _raed50e717If27() {
	__ractx._raed50e717IfInit29()
	if __ractx._raed50e717Cond28() {
		__ractx._raed50e717Then30()
	}
}
func (__ractx *_raed50e717Ctx) _raed50e717Cond33() bool {
	return __ractx.v9 == nil
}
func (__ractx *_raed50e717Ctx) _raed50e717IfInit34() {
	__ractx.v9 = __ractx.v2.AllowsExec("sh")
}
func (__ractx *_raed50e717Ctx) _raed50e717Step36() {
	__ractx.v0.Fatal("the child capability should not gain executables the parent does not have")
}
func (__ractx *_raed50e717Ctx) _raed50e717Then35() {
	__ractx._raed50e717Step36()
}
func (__ractx *_raed50e717Ctx) _raed50e717If32() {
	__ractx._raed50e717IfInit34()
	if __ractx._raed50e717Cond33() {
		__ractx._raed50e717Then35()
	}
}
func (__ractx *_raed50e717Ctx) _raed50e717RangeValue38() {
	__ractx.t12 = kindSet(__ractx.v2.Kinds())
}
func (__ractx *_raed50e717Ctx) _raed50e717Cond41() bool {
	return !kindSet(__ractx.v1.Kinds())[__ractx.v10]
}
func (__ractx *_raed50e717Ctx) _raed50e717Step43() {
	__ractx.v0.Fatalf("the child capability added a kind the parent does not have: %q", __ractx.v10)
}
func (__ractx *_raed50e717Ctx) _raed50e717Then42() {
	__ractx._raed50e717Step43()
}
func (__ractx *_raed50e717Ctx) _raed50e717If40() {
	if __ractx._raed50e717Cond41() {
		__ractx._raed50e717Then42()
	}
}
func (__ractx *_raed50e717Ctx) _raed50e717Loop39() {
	__ractx._raed50e717If40()
}
func (__ractx *_raed50e717Ctx) _raed50e717Range37() {
	__ractx._raed50e717RangeValue38()
	for __ractx.v10 = range __ractx.t12 {
		if _raed50e717RunLoop(1, func() {
			__ractx._raed50e717Loop39()
		}) {
			return
		}
	}
}
func (__ractx *_raed50e717Ctx) execute() {
	__ractx._raed50e717Step1()
	__ractx._raed50e717Step2()
	__ractx._raed50e717If3()
	__ractx._raed50e717If7()
	__ractx._raed50e717If12()
	__ractx._raed50e717If17()
	__ractx._raed50e717If22()
	__ractx._raed50e717If27()
	__ractx._raed50e717If32()
	__ractx._raed50e717Range37()
}

var _raed50e717Return = &struct{}{}

type _raed50e717Loop struct {
	id        int
	breakLoop bool
}

func _raed50e717RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raed50e717RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raed50e717Return {
		panic(value)
	}
}
