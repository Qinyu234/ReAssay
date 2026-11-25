package gate

import (
	"fmt"
	"sort"
	"strings"
)

func (__ractx *_raf8625f78Ctx) _raf8625f78CaseBody17() {
	__ractx._raf8625f78Step18()
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Case19() bool {
	return __ractx.v3.denyReassay && (__ractx.v8 == "reassay" || strings.HasPrefix(__ractx.v8, "reassay/"))
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Step21() {
	__ractx.v7 = append(__ractx.v7, __ractx.v8)
}
func (__ractx *_raf8625f78Ctx) _raf8625f78CaseBody20() {
	__ractx._raf8625f78Step21()
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Case22() bool {
	return __ractx.v3.allowedReassay != nil && (__ractx.v8 == "reassay" || strings.HasPrefix(__ractx.v8, "reassay/"))
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Cond25() bool {
	return !__ractx.v3.allowedReassay[__ractx.v8]
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Step27() {
	__ractx.v7 = append(__ractx.v7, __ractx.v8)
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Then26() {
	__ractx._raf8625f78Step27()
}
func (__ractx *_raf8625f78Ctx) _raf8625f78If24() {
	if __ractx._raf8625f78Cond25() {
		__ractx._raf8625f78Then26()
	}
}
func (__ractx *_raf8625f78Ctx) _raf8625f78CaseBody23() {
	__ractx._raf8625f78If24()
}
func (__ractx *_raf8625f78Ctx) _raf8625f78SwitchEnd28() {
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Case29() {
	if __ractx._raf8625f78Case22() {
		__ractx._raf8625f78CaseBody23()
		return
	} else {
		__ractx._raf8625f78SwitchEnd28()
	}
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Case30() {
	if __ractx._raf8625f78Case19() {
		__ractx._raf8625f78CaseBody20()
		return
	} else {
		__ractx._raf8625f78Case29()
	}
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Case31() {
	if __ractx._raf8625f78Case16() {
		__ractx._raf8625f78CaseBody17()
		return
	} else {
		__ractx._raf8625f78Case30()
	}
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Switch15() {
	__ractx._raf8625f78Case31()
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Loop10() {
	__ractx._raf8625f78If11()
	__ractx._raf8625f78Switch15()
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Range8() {
	__ractx._raf8625f78RangeValue9()
	for _, __ractx.v8 = range __ractx.t11 {
		if _raf8625f78RunLoop(2, func() {
			__ractx._raf8625f78Loop10()
		}) {
			return
		}
	}
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Cond33() bool {
	return len(__ractx.v7) > 0
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Step35() {
	sort.Strings(__ractx.v7)
	gateFail(gateFailArgs{t: __ractx.v0, file: "go/" + __ractx.v3.pkg,
		line: 0, expected: __ractx.v3.desc,
		actual: fmt.Sprintf("forbidden imports: %v; all imports of this package: %v; reas"+"say/* among them: %v",
			__ractx.v7, __ractx.v5, __ractx.v6), fix: "move cross-layer dependencies into cmd/ assembly, or reverse" +
			" to an allowed direction; do not import upper layers from li" + "brary packages"})
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Then34() {
	__ractx._raf8625f78Step35()
}
