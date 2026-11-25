package shell

import (
	"os/exec"
	"path/filepath"
	"strings"
)

func resolveCommand(name string) (result1 string) {
	__ractx := &_ra6c597d43Ctx{v0: name}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra6c597d43RecoverReturn(value)
	}()
	defer func() {
		_ra6c597d43RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra6c597d43Ctx struct {
	v0     string
	t1     string
	v2     string
	v3     error
	defers []func()
}

func (__ractx *_ra6c597d43Ctx) _ra6c597d43Cond2() bool {
	return filepath.IsAbs(__ractx.v0) || strings.ContainsAny(__ractx.v0, `/\`)
}
func (__ractx *_ra6c597d43Ctx) _ra6c597d43Then3() {
	{
		__ractx.t1 = __ractx.v0
		panic(_ra6c597d43Return)
	}
}
func (__ractx *_ra6c597d43Ctx) _ra6c597d43If1() {
	if __ractx._ra6c597d43Cond2() {
		__ractx._ra6c597d43Then3()
	}
}
func (__ractx *_ra6c597d43Ctx) _ra6c597d43Cond5() bool {
	return __ractx.v3 == nil
}
func (__ractx *_ra6c597d43Ctx) _ra6c597d43IfInit6() {
	__ractx.v2, __ractx.v3 = exec.LookPath(__ractx.v0)
}
func (__ractx *_ra6c597d43Ctx) _ra6c597d43Then7() {
	{
		__ractx.t1 = __ractx.v2
		panic(_ra6c597d43Return)
	}
}
func (__ractx *_ra6c597d43Ctx) _ra6c597d43If4() {
	__ractx._ra6c597d43IfInit6()
	if __ractx._ra6c597d43Cond5() {
		__ractx._ra6c597d43Then7()
	}
}
func (__ractx *_ra6c597d43Ctx) execute() {
	__ractx._ra6c597d43If1()
	__ractx._ra6c597d43If4()
	{
		__ractx.t1 = __ractx.v0
		panic(_ra6c597d43Return)
	}
}

var _ra6c597d43Return = &struct{}{}

type _ra6c597d43Loop struct {
	id        int
	breakLoop bool
}

func _ra6c597d43RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6c597d43RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6c597d43Return {
		panic(value)
	}
}
func _ra6c597d43RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6c597d43RecoverLoop(id, recover())
	}()
	fn()
	return
}
