package world

func (__ractx *_racb3d45d8Ctx) _racb3d45d8Range27() {
	__ractx._racb3d45d8RangeValue28()
	for __ractx.v13, __ractx.v14 = range __ractx.t18 {
		if _racb3d45d8RunLoop(2, func() {
			__ractx._racb3d45d8Loop29()
		}) {
			return
		}
	}
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Step34() {
	__ractx.v15 = __ractx.v12[:0]
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8RangeValue36() {
	__ractx.t19 = __ractx.v12
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Cond39() bool {
	return __ractx.v16 <= len(__ractx.v0.Lines)
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Step41() {
	__ractx.v15 = append(__ractx.v15, __ractx.v16)
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Then40() {
	__ractx._racb3d45d8Step41()
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8If38() {
	if __ractx._racb3d45d8Cond39() {
		__ractx._racb3d45d8Then40()
	}
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Loop37() {
	__ractx._racb3d45d8If38()
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Range35() {
	__ractx._racb3d45d8RangeValue36()
	for _, __ractx.v16 = range __ractx.t19 {
		if _racb3d45d8RunLoop(3, func() {
			__ractx._racb3d45d8Loop37()
		}) {
			return
		}
	}
}
func (__ractx *_racb3d45d8Ctx) execute() {
	__ractx._racb3d45d8Step1()
	__ractx._racb3d45d8If2()
	__ractx._racb3d45d8If5()
	__ractx._racb3d45d8Step20()
	__ractx._racb3d45d8If21()
	__ractx._racb3d45d8If24()
	{
		__ractx.v12 = *new([]int)
	}
	__ractx._racb3d45d8Range27()
	__ractx._racb3d45d8Step34()
	__ractx._racb3d45d8Range35()
	{
		__ractx.t4, __ractx.t5 = pickUnique(__ractx.v15, __ractx.v3, errGoneAnchor)
		panic(_racb3d45d8Return)
	}
}

var _racb3d45d8Return = &struct{}{}

type _racb3d45d8Loop struct {
	id        int
	breakLoop bool
}

func _racb3d45d8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _racb3d45d8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _racb3d45d8Return {
		panic(value)
	}
}
func _racb3d45d8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _racb3d45d8RecoverLoop(id, recover())
	}()
	fn()
	return
}
