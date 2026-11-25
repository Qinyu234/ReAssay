package perm

import (
	"fmt"
	"strings"
)

func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6If13() {
	if __ractx._rae9a04ca6Cond14() {
		__ractx._rae9a04ca6Then15()
	}
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Step16() {
	__ractx.v3 = strings.TrimRight(__ractx.v0, "/")
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Cond18() bool {
	return __ractx.v3 == ""
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Then19() {
	{
		__ractx.t1, __ractx.t2 = "", fmt.Errorf("invalid scope: the path prefix %q is empty", __ractx.v0)
		panic(_rae9a04ca6Return)
	}
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6If17() {
	if __ractx._rae9a04ca6Cond18() {
		__ractx._rae9a04ca6Then19()
	}
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Step20() {
	__ractx.v4 = strings.Split(__ractx.v3, "/")
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6RangeValue22() {
	__ractx.t7 = __ractx.v4
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Case25() bool {
	return _rae9a04ca6Any(func() bool {
		return __ractx.t8 == ""
	}, func() bool {
		return __ractx.t8 == "."
	}, func() bool {
		return __ractx.t8 == ".."
	})
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6CaseBody26() {
	{
		__ractx.t1, __ractx.t2 = "",
			fmt.Errorf("invalid scope: the path prefix %q contains an empty, . or .. path segment", __ractx.v0)
		panic(_rae9a04ca6Return)
	}
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6SwitchEnd27() {
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Case28() {
	if __ractx._rae9a04ca6Case25() {
		__ractx._rae9a04ca6CaseBody26()
		return
	} else {
		__ractx._rae9a04ca6SwitchEnd27()
	}
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Switch24() {
	__ractx.t8 = __ractx.v5
	__ractx._rae9a04ca6Case28()
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Loop23() {
	__ractx._rae9a04ca6Switch24()
}
func (__ractx *_rae9a04ca6Ctx) _rae9a04ca6Range21() {
	__ractx._rae9a04ca6RangeValue22()
	for _, __ractx.v5 = range __ractx.t7 {
		if _rae9a04ca6RunLoop(1, func() {
			__ractx._rae9a04ca6Loop23()
		}) {
			return
		}
	}
}
func (__ractx *_rae9a04ca6Ctx) execute() {
	__ractx._rae9a04ca6If1()
	__ractx._rae9a04ca6If4()
	__ractx._rae9a04ca6If7()
	__ractx._rae9a04ca6If10()
	__ractx._rae9a04ca6If13()
	__ractx._rae9a04ca6Step16()
	__ractx._rae9a04ca6If17()
	__ractx._rae9a04ca6Step20()
	__ractx._rae9a04ca6Range21()
	{
		__ractx.t1, __ractx.t2 = strings.Join(__ractx.v4, "/"), nil
		panic(_rae9a04ca6Return)
	}
}

var _rae9a04ca6Return = &struct{}{}

type _rae9a04ca6Loop struct {
	id        int
	breakLoop bool
}
