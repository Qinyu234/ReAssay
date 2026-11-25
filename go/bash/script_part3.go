package bash

func (a Atom) Write() (result1 bool) {
	__ractx := &_ra1221e187Ctx{v0: a}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra1221e187RecoverReturn(value)
	}()
	defer func() {
		_ra1221e187RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra1221e187Ctx struct {
	v0     Atom
	t1     bool
	defers []func()
}

func (__ractx *_ra1221e187Ctx) _ra1221e187Cond2() bool {
	return __ractx.v0.External != nil
}
func (__ractx *_ra1221e187Ctx) _ra1221e187Cond5() bool {
	return len(__ractx.v0.External) == 0
}
func (__ractx *_ra1221e187Ctx) _ra1221e187Then6() {
	{
		__ractx.t1 = true
		panic(_ra1221e187Return)
	}
}
func (__ractx *_ra1221e187Ctx) _ra1221e187If4() {
	if __ractx._ra1221e187Cond5() {
		__ractx._ra1221e187Then6()
	}
}
func (__ractx *_ra1221e187Ctx) _ra1221e187Then3() {
	__ractx._ra1221e187If4()
	{
		__ractx.t1 = !externalReadOnly(__ractx.v0.External[0], __ractx.v0.External)
		panic(_ra1221e187Return)
	}
}
func (__ractx *_ra1221e187Ctx) _ra1221e187If1() {
	if __ractx._ra1221e187Cond2() {
		__ractx._ra1221e187Then3()
	}
}
func (__ractx *_ra1221e187Ctx) _ra1221e187Cond8() bool {
	return __ractx.v0.Step == nil
}
func (__ractx *_ra1221e187Ctx) _ra1221e187Then9() {
	{
		__ractx.t1 = false
		panic(_ra1221e187Return)
	}
}
func (__ractx *_ra1221e187Ctx) _ra1221e187If7() {
	if __ractx._ra1221e187Cond8() {
		__ractx._ra1221e187Then9()
	}
}
func (__ractx *_ra1221e187Ctx) execute() {
	__ractx._ra1221e187If1()
	__ractx._ra1221e187If7()
	{
		__ractx.t1 = __ractx.v0.Step.write()
		panic(_ra1221e187Return)
	}
}

var _ra1221e187Return = &struct{}{}

type _ra1221e187Loop struct {
	id        int
	breakLoop bool
}

func _ra1221e187RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1221e187RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1221e187Return {
		panic(value)
	}
}
