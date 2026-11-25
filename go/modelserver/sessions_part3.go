package modelserver

import "net/http"

func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9If1() {
	if __ractx._rab40f9dd9Cond2() {
		__ractx._rab40f9dd9Then3()
	}
}
func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9Step4() {
	__ractx.v3, __ractx.v4 = searchLimit(__ractx.v2.URL.Query().Get("limit"))
}
func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9Cond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9Step8() {
	writeServiceError(__ractx.v1, __ractx.v4)
}
func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9Then7() {
	__ractx._rab40f9dd9Step8()
	{
		panic(_rab40f9dd9Return)
	}
}
func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9If5() {
	if __ractx._rab40f9dd9Cond6() {
		__ractx._rab40f9dd9Then7()
	}
}
func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9Step9() {
	__ractx.v5, __ractx.v4 = __ractx.v0.sessions.Search(__ractx.v2.URL.Query().Get("q"), __ractx.v3)
}
func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9Cond11() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9Step13() {
	writeServiceError(__ractx.v1, storeError(__ractx.v4))
}
func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9Then12() {
	__ractx._rab40f9dd9Step13()
	{
		panic(_rab40f9dd9Return)
	}
}
func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9If10() {
	if __ractx._rab40f9dd9Cond11() {
		__ractx._rab40f9dd9Then12()
	}
}
func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9Step14() {
	__ractx.v6 = make([]SessionSummary, 0, len(__ractx.v5))
}
func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9RangeValue16() {
	__ractx.t9 = __ractx.v5
}
func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9Step18() {
	__ractx.v6 = append(__ractx.v6, summarizeSession(__ractx.v7))
}
func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9Loop17() {
	__ractx._rab40f9dd9Step18()
}
func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9Range15() {
	__ractx._rab40f9dd9RangeValue16()
	for _, __ractx.v7 = range __ractx.t9 {
		if _rab40f9dd9RunLoop(1, func() {
			__ractx._rab40f9dd9Loop17()
		}) {
			return
		}
	}
}
func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9Step19() {
	writeJSON(__ractx.v1, http.StatusOK, map[string]any{"sessions": __ractx.v6})
}
func (__ractx *_rab40f9dd9Ctx) execute() {
	__ractx._rab40f9dd9If1()
	__ractx._rab40f9dd9Step4()
	__ractx._rab40f9dd9If5()
	__ractx._rab40f9dd9Step9()
	__ractx._rab40f9dd9If10()
	__ractx._rab40f9dd9Step14()
	__ractx._rab40f9dd9Range15()
	__ractx._rab40f9dd9Step19()
}

var _rab40f9dd9Return = &struct{}{}

type _rab40f9dd9Loop struct {
	id        int
	breakLoop bool
}
