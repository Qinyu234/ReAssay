package bash

func _raa56a4751Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (r *readPaths) file(arg string) {
	__ractx := &_rad90a9f7Ctx{v0: r, v1: arg}
	defer func() {
		value := recover()
		_rad90a9f7RecoverReturn(value)
	}()
	defer func() {
		_rad90a9f7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rad90a9f7Ctx struct {
	v0     *readPaths
	v1     string
	v2     string
	v3     error
	v4     bool
	defers []func()
}

func (__ractx *_rad90a9f7Ctx) _rad90a9f7Step1() {
	__ractx.v2, __ractx.v3 = __ractx.v0.mount.Relative(__ractx.v0.cwd, __ractx.v1, __ractx.v1)
}
func (__ractx *_rad90a9f7Ctx) _rad90a9f7Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rad90a9f7Ctx) _rad90a9f7Then4() {
	{
		panic(_rad90a9f7Return)
	}
}
func (__ractx *_rad90a9f7Ctx) _rad90a9f7If2() {
	if __ractx._rad90a9f7Cond3() {
		__ractx._rad90a9f7Then4()
	}
}
func (__ractx *_rad90a9f7Ctx) _rad90a9f7Step5() {
	__ractx.v4, __ractx.v3 = __ractx.v0.world.ExistsFile(__ractx.v2)
}
func (__ractx *_rad90a9f7Ctx) _rad90a9f7Cond7() bool {
	return __ractx.v3 != nil || !__ractx.v4
}
func (__ractx *_rad90a9f7Ctx) _rad90a9f7Then8() {
	{
		panic(_rad90a9f7Return)
	}
}
func (__ractx *_rad90a9f7Ctx) _rad90a9f7If6() {
	if __ractx._rad90a9f7Cond7() {
		__ractx._rad90a9f7Then8()
	}
}
func (__ractx *_rad90a9f7Ctx) _rad90a9f7Step9() {
	__ractx.v0.seen[__ractx.v2] = true
}
func (__ractx *_rad90a9f7Ctx) execute() {
	__ractx._rad90a9f7Step1()
	__ractx._rad90a9f7If2()
	__ractx._rad90a9f7Step5()
	__ractx._rad90a9f7If6()
	__ractx._rad90a9f7Step9()
}

var _rad90a9f7Return = &struct{}{}

type _rad90a9f7Loop struct {
	id        int
	breakLoop bool
}

func _rad90a9f7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad90a9f7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad90a9f7Return {
		panic(value)
	}
}
