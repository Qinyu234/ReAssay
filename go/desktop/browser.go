package desktop

import (
	"os"
	"os/exec"
)

func FindBrowser() (result1 string, result2 error) {
	__ractx := &_rab8e24e96Ctx{}
	defer func() {
		value := recover()
		result1 = __ractx.t0
		result2 = __ractx.t1
		_rab8e24e96RecoverReturn(value)
	}()
	defer func() {
		_rab8e24e96RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab8e24e96Ctx struct {
	t0     string
	t1     error
	v2     string
	v3     string
	v4     error
	v5     string
	v6     os.FileInfo
	v7     error
	defers []func()
	t9     []string
	t10    []string
}

func (__ractx *_rab8e24e96Ctx) _rab8e24e96RangeValue2() {
	__ractx.t9 = []string{"msedge", "chrome", "google-chrome", "chromium", "chromium-browser"}
}
func (__ractx *_rab8e24e96Ctx) _rab8e24e96Cond5() bool {
	return __ractx.v4 == nil
}
func (__ractx *_rab8e24e96Ctx) _rab8e24e96IfInit6() {
	__ractx.v3, __ractx.v4 = exec.LookPath(__ractx.v2)
}
func (__ractx *_rab8e24e96Ctx) _rab8e24e96Then7() {
	{
		__ractx.t0, __ractx.t1 = __ractx.v3, nil
		panic(_rab8e24e96Return)
	}
}
func (__ractx *_rab8e24e96Ctx) _rab8e24e96If4() {
	__ractx._rab8e24e96IfInit6()
	if __ractx._rab8e24e96Cond5() {
		__ractx._rab8e24e96Then7()
	}
}
func (__ractx *_rab8e24e96Ctx) _rab8e24e96Loop3() {
	__ractx._rab8e24e96If4()
}
func (__ractx *_rab8e24e96Ctx) _rab8e24e96Range1() {
	__ractx._rab8e24e96RangeValue2()
	for _, __ractx.v2 = range __ractx.t9 {
		if _rab8e24e96RunLoop(1, func() {
			__ractx._rab8e24e96Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_rab8e24e96Ctx) _rab8e24e96RangeValue9() {
	__ractx.t10 = browserPaths()
}
func (__ractx *_rab8e24e96Ctx) _rab8e24e96Cond12() bool {
	return __ractx.v7 == nil && !__ractx.v6.IsDir()
}
func (__ractx *_rab8e24e96Ctx) _rab8e24e96IfInit13() {
	__ractx.v6, __ractx.v7 = os.Stat(__ractx.v5)
}
func (__ractx *_rab8e24e96Ctx) _rab8e24e96Then14() {
	{
		__ractx.t0, __ractx.t1 = __ractx.v5, nil
		panic(_rab8e24e96Return)
	}
}
func (__ractx *_rab8e24e96Ctx) _rab8e24e96If11() {
	__ractx._rab8e24e96IfInit13()
	if __ractx._rab8e24e96Cond12() {
		__ractx._rab8e24e96Then14()
	}
}
func (__ractx *_rab8e24e96Ctx) _rab8e24e96Loop10() {
	__ractx._rab8e24e96If11()
}
