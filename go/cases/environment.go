package cases

import (
	"os"
	"strings"
)

func commandEnv(command Command, dir string) (result1 []string) {
	__ractx := &_rad13ea11dCtx{v0: command, v1: dir}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rad13ea11dRecoverReturn(value)
	}()
	defer func() {
		_rad13ea11dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rad13ea11dCtx struct {
	v0     Command
	v1     string
	t2     []string
	v3     map[string]string
	v4     string
	v5     string
	v6     string
	v7     bool
	v8     map[string]string
	v9     string
	v10    string
	v11    string
	v12    string
	defers []func()
	t14    []string
	t15    map[string]string
	t16    map[string]string
}

func (__ractx *_rad13ea11dCtx) _rad13ea11dStep1() {
	__ractx.v3 = make(map[string]string)
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dRangeValue3() {
	__ractx.t14 = os.Environ()
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dStep5() {
	__ractx.v5, __ractx.v6, __ractx.v7 = strings.Cut(__ractx.v4, "=")
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dCond7() bool {
	return __ractx.v7
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dStep9() {
	__ractx.v3[__ractx.v5] = __ractx.v6
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dThen8() {
	__ractx._rad13ea11dStep9()
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dIf6() {
	if __ractx._rad13ea11dCond7() {
		__ractx._rad13ea11dThen8()
	}
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dLoop4() {
	__ractx._rad13ea11dStep5()
	__ractx._rad13ea11dIf6()
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dRange2() {
	__ractx._rad13ea11dRangeValue3()
	for _, __ractx.v4 = range __ractx.t14 {
		if _rad13ea11dRunLoop(1, func() {
			__ractx._rad13ea11dLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dStep10() {
	__ractx.v8 = map[string]string{"CARGO_NET_OFFLINE": "true",
		"GOTOOLCHAIN": "local", "GOPROXY": "off", "GOSUMDB": "off",
		"CGO_ENABLED": "1", "PYTHONDONTWRITEBYTECODE": "1", "PYTHONHASHSEED": "0", "TZ": "UTC"}
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dRangeValue12() {
	__ractx.t15 = __ractx.v8
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dStep14() {
	setEnv(__ractx.v3, __ractx.v9, __ractx.v10)
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dLoop13() {
	__ractx._rad13ea11dStep14()
}
