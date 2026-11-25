package desktop

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

func validateStaticDir(path string) (result1 error) {
	__ractx := &_rab80cbf81Ctx{v0: path}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rab80cbf81RecoverReturn(value)
	}()
	defer func() {
		_rab80cbf81RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab80cbf81Ctx struct {
	v0     string
	t1     error
	v2     os.FileInfo
	v3     error
	defers []func()
}

func (__ractx *_rab80cbf81Ctx) _rab80cbf81Cond2() bool {
	return strings.TrimSpace(__ractx.v0) == ""
}
func (__ractx *_rab80cbf81Ctx) _rab80cbf81Then3() {
	{
		__ractx.t1 = errors.New("desktop: static directory is required")
		panic(_rab80cbf81Return)
	}
}
func (__ractx *_rab80cbf81Ctx) _rab80cbf81If1() {
	if __ractx._rab80cbf81Cond2() {
		__ractx._rab80cbf81Then3()
	}
}
func (__ractx *_rab80cbf81Ctx) _rab80cbf81Step4() {
	__ractx.v2, __ractx.v3 = os.Stat(__ractx.v0)
}
func (__ractx *_rab80cbf81Ctx) _rab80cbf81Cond6() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rab80cbf81Ctx) _rab80cbf81Then7() {
	{
		__ractx.t1 = fmt.Errorf("desktop: static directory: %w", __ractx.v3)
		panic(_rab80cbf81Return)
	}
}
func (__ractx *_rab80cbf81Ctx) _rab80cbf81If5() {
	if __ractx._rab80cbf81Cond6() {
		__ractx._rab80cbf81Then7()
	}
}
func (__ractx *_rab80cbf81Ctx) _rab80cbf81Cond9() bool {
	return !__ractx.v2.IsDir()
}
func (__ractx *_rab80cbf81Ctx) _rab80cbf81Then10() {
	{
		__ractx.t1 = errors.New("desktop: static path is not a directory")
		panic(_rab80cbf81Return)
	}
}
func (__ractx *_rab80cbf81Ctx) _rab80cbf81If8() {
	if __ractx._rab80cbf81Cond9() {
		__ractx._rab80cbf81Then10()
	}
}
func (__ractx *_rab80cbf81Ctx) execute() {
	__ractx._rab80cbf81If1()
	__ractx._rab80cbf81Step4()
	__ractx._rab80cbf81If5()
	__ractx._rab80cbf81If8()
	{
		__ractx.t1 = nil
		panic(_rab80cbf81Return)
	}
}

var _rab80cbf81Return = &struct{}{}

type _rab80cbf81Loop struct {
	id        int
	breakLoop bool
}

func _rab80cbf81RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
