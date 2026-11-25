package filesystem

func (__ractx *_rafbc89e75Ctx) _rafbc89e75If28() {
	if __ractx._rafbc89e75Cond29() {
		__ractx._rafbc89e75Then30()
	}
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Cond33() bool {
	return __ractx.v8 != 2
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Step35() {
	__ractx.v0.Fatalf("undid %d records, want 2", __ractx.v8)
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Then34() {
	__ractx._rafbc89e75Step35()
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75If32() {
	if __ractx._rafbc89e75Cond33() {
		__ractx._rafbc89e75Then34()
	}
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75RangeValue37() {
	__ractx.t13 = []string{"x.txt", "y.txt"}
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Cond40() bool {
	return __ractx.v10
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75IfInit41() {
	__ractx.v10, _ = __ractx.v2.ExistsFile(__ractx.v9)
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Step43() {
	__ractx.v0.Errorf("%s survived undo -g", __ractx.v9)
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Then42() {
	__ractx._rafbc89e75Step43()
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75If39() {
	__ractx._rafbc89e75IfInit41()
	if __ractx._rafbc89e75Cond40() {
		__ractx._rafbc89e75Then42()
	}
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Loop38() {
	__ractx._rafbc89e75If39()
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Range36() {
	__ractx._rafbc89e75RangeValue37()
	for _, __ractx.v9 = range __ractx.t13 {
		if _rafbc89e75RunLoop(2, func() {
			__ractx._rafbc89e75Loop38()
		}) {
			return
		}
	}
}
func (__ractx *_rafbc89e75Ctx) execute() {
	__ractx._rafbc89e75Step1()
	__ractx._rafbc89e75Step2()
	__ractx._rafbc89e75Step3()
	__ractx._rafbc89e75If4()
	__ractx._rafbc89e75If8()
	__ractx._rafbc89e75Range12()
	__ractx._rafbc89e75If23()
	__ractx._rafbc89e75Step27()
	__ractx._rafbc89e75If28()
	__ractx._rafbc89e75If32()
	__ractx._rafbc89e75Range36()
}

var _rafbc89e75Return = &struct{}{}

type _rafbc89e75Loop struct {
	id        int
	breakLoop bool
}

func _rafbc89e75RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafbc89e75RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafbc89e75Return {
		panic(value)
	}
}
