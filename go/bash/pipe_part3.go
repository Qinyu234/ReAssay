package bash

func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Then36() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v15
		panic(_ra9fe2ed85Return)
	}
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85If34() {
	if __ractx._ra9fe2ed85Cond35() {
		__ractx._ra9fe2ed85Then36()
	}
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Step37() {
	__ractx.v16, __ractx.v15 = parseFilter(__ractx.v14)
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Cond39() bool {
	return __ractx.v15 != nil
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Then40() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v15
		panic(_ra9fe2ed85Return)
	}
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85If38() {
	if __ractx._ra9fe2ed85Cond39() {
		__ractx._ra9fe2ed85Then40()
	}
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Step41() {
	_ = __ractx.v12
	__ractx.v11.stages = append(__ractx.v11.stages, __ractx.v16)
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Loop32() {
	__ractx._ra9fe2ed85Step33()
	__ractx._ra9fe2ed85If34()
	__ractx._ra9fe2ed85Step37()
	__ractx._ra9fe2ed85If38()
	__ractx._ra9fe2ed85Step41()
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Range30() {
	__ractx._ra9fe2ed85RangeValue31()
	for __ractx.v12, __ractx.v13 = range __ractx.t21 {
		if _ra9fe2ed85RunLoop(4, func() {
			__ractx._ra9fe2ed85Loop32()
		}) {
			return
		}
	}
}
func (__ractx *_ra9fe2ed85Ctx) execute() {
	{
		__ractx.v3 = *new([][]Token)
	}
	__ractx._ra9fe2ed85Step1()
	__ractx._ra9fe2ed85Range2()
	__ractx._ra9fe2ed85Step9()
	__ractx._ra9fe2ed85Range10()
	__ractx._ra9fe2ed85Step22()
	__ractx._ra9fe2ed85If23()
	__ractx._ra9fe2ed85If26()
	__ractx._ra9fe2ed85Step29()
	__ractx._ra9fe2ed85Range30()
	{
		__ractx.t1, __ractx.t2 = __ractx.v11, nil
		panic(_ra9fe2ed85Return)
	}
}

var _ra9fe2ed85Return = &struct{}{}

type _ra9fe2ed85Loop struct {
	id        int
	breakLoop bool
}

func _ra9fe2ed85RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9fe2ed85RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9fe2ed85Return {
		panic(value)
	}
}
func _ra9fe2ed85RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9fe2ed85RecoverLoop(id, recover())
	}()
	fn()
	return
}
