package modelserver

import "net/http"

type _rab8d8eb71Ctx struct {
	v0     *Server
	v1     http.ResponseWriter
	v2     *http.Request
	v3     SendSessionRequest
	v4     error
	v5     *ChatResponse
	v6     error
	defers []func()
}

func (__ractx *_rab8d8eb71Ctx) _rab8d8eb71Cond2() bool {
	return !__ractx.v0.require(__ractx.v1, __ractx.v2)
}
func (__ractx *_rab8d8eb71Ctx) _rab8d8eb71Then3() {
	{
		panic(_rab8d8eb71Return)
	}
}
func (__ractx *_rab8d8eb71Ctx) _rab8d8eb71If1() {
	if __ractx._rab8d8eb71Cond2() {
		__ractx._rab8d8eb71Then3()
	}
}
func (__ractx *_rab8d8eb71Ctx) _rab8d8eb71Cond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rab8d8eb71Ctx) _rab8d8eb71IfInit6() {
	__ractx.v4 = decodeJSON(__ractx.v2, &__ractx.v3)
}
func (__ractx *_rab8d8eb71Ctx) _rab8d8eb71Step8() {
	writeServiceError(__ractx.v1, __ractx.v4)
}
func (__ractx *_rab8d8eb71Ctx) _rab8d8eb71Then7() {
	__ractx._rab8d8eb71Step8()
	{
		panic(_rab8d8eb71Return)
	}
}
func (__ractx *_rab8d8eb71Ctx) _rab8d8eb71If4() {
	__ractx._rab8d8eb71IfInit6()
	if __ractx._rab8d8eb71Cond5() {
		__ractx._rab8d8eb71Then7()
	}
}
func (__ractx *_rab8d8eb71Ctx) _rab8d8eb71Step9() {
	__ractx.v5, __ractx.v6 = __ractx.v0.sendSession(__ractx.v2.Context(), __ractx.v2.PathValue("id"), __ractx.v3)
}
func (__ractx *_rab8d8eb71Ctx) _rab8d8eb71Cond11() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rab8d8eb71Ctx) _rab8d8eb71Step13() {
	writeServiceError(__ractx.v1, __ractx.v6)
}
func (__ractx *_rab8d8eb71Ctx) _rab8d8eb71Then12() {
	__ractx._rab8d8eb71Step13()
	{
		panic(_rab8d8eb71Return)
	}
}
func (__ractx *_rab8d8eb71Ctx) _rab8d8eb71If10() {
	if __ractx._rab8d8eb71Cond11() {
		__ractx._rab8d8eb71Then12()
	}
}
func (__ractx *_rab8d8eb71Ctx) _rab8d8eb71Step14() {
	writeJSON(__ractx.v1, http.StatusOK, __ractx.v5)
}
func (__ractx *_rab8d8eb71Ctx) execute() {
	__ractx._rab8d8eb71If1()
	{
		__ractx.v3 = *new(SendSessionRequest)
	}
	__ractx._rab8d8eb71If4()
	__ractx._rab8d8eb71Step9()
	__ractx._rab8d8eb71If10()
	__ractx._rab8d8eb71Step14()
}

var _rab8d8eb71Return = &struct{}{}

type _rab8d8eb71Loop struct {
	id        int
	breakLoop bool
}

func _rab8d8eb71RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
