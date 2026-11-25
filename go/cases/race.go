package cases

import "os/exec"

func raceToolchainMissing(variant Variant) (result1 string) {
	__ractx := &_ra2bda2a53Ctx{v0: variant}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra2bda2a53RecoverReturn(value)
	}()
	defer func() {
		_ra2bda2a53RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra2bda2a53Ctx struct {
	v0     Variant
	t1     string
	v2     string
	v3     error
	defers []func()
	t5     []string
}

func (__ractx *_ra2bda2a53Ctx) _ra2bda2a53Cond2() bool {
	return !usesRace(__ractx.v0)
}
func (__ractx *_ra2bda2a53Ctx) _ra2bda2a53Then3() {
	{
		__ractx.t1 = ""
		panic(_ra2bda2a53Return)
	}
}
func (__ractx *_ra2bda2a53Ctx) _ra2bda2a53If1() {
	if __ractx._ra2bda2a53Cond2() {
		__ractx._ra2bda2a53Then3()
	}
}
func (__ractx *_ra2bda2a53Ctx) _ra2bda2a53RangeValue5() {
	__ractx.t5 = []string{"gcc", "clang"}
}
func (__ractx *_ra2bda2a53Ctx) _ra2bda2a53Cond8() bool {
	return __ractx.v3 == nil
}
func (__ractx *_ra2bda2a53Ctx) _ra2bda2a53IfInit9() {
	_, __ractx.v3 = exec.LookPath(__ractx.v2)
}
func (__ractx *_ra2bda2a53Ctx) _ra2bda2a53Then10() {
	{
		__ractx.t1 = ""
		panic(_ra2bda2a53Return)
	}
}
func (__ractx *_ra2bda2a53Ctx) _ra2bda2a53If7() {
	__ractx._ra2bda2a53IfInit9()
	if __ractx._ra2bda2a53Cond8() {
		__ractx._ra2bda2a53Then10()
	}
}
func (__ractx *_ra2bda2a53Ctx) _ra2bda2a53Loop6() {
	__ractx._ra2bda2a53If7()
}
func (__ractx *_ra2bda2a53Ctx) _ra2bda2a53Range4() {
	__ractx._ra2bda2a53RangeValue5()
	for _, __ractx.v2 = range __ractx.t5 {
		if _ra2bda2a53RunLoop(1, func() {
			__ractx._ra2bda2a53Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_ra2bda2a53Ctx) execute() {
	__ractx._ra2bda2a53If1()
	__ractx._ra2bda2a53Range4()
	{
		__ractx.t1 = "go -race requires gcc or clang"
		panic(_ra2bda2a53Return)
	}
}

var _ra2bda2a53Return = &struct{}{}

type _ra2bda2a53Loop struct {
	id        int
	breakLoop bool
}

func _ra2bda2a53RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
