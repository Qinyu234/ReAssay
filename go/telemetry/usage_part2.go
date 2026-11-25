package telemetry

import "encoding/json"

func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Then18() {
	__ractx._rab6c1ee15Step19()
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15If16() {
	if __ractx._rab6c1ee15Cond17() {
		__ractx._rab6c1ee15Then18()
	}
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Else15() {
	__ractx._rab6c1ee15If16()
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Cond21() bool {
	return __ractx.v8
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Step23() {
	__ractx.v2["cache_read_input_tokens"] = __ractx.v7
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Then22() {
	__ractx._rab6c1ee15Step23()
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15If20() {
	if __ractx._rab6c1ee15Cond21() {
		__ractx._rab6c1ee15Then22()
	}
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Cond25() bool {
	return __ractx.v10
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Step27() {
	__ractx.v2["cache_creation_input_tokens"] = __ractx.v9
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Then26() {
	__ractx._rab6c1ee15Step27()
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15If24() {
	if __ractx._rab6c1ee15Cond25() {
		__ractx._rab6c1ee15Then26()
	}
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Cond29() bool {
	return len(__ractx.v2) == 0
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Then30() {
	{
		__ractx.t1 = ""
		panic(_rab6c1ee15Return)
	}
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15If28() {
	if __ractx._rab6c1ee15Cond29() {
		__ractx._rab6c1ee15Then30()
	}
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Step31() {
	__ractx.v13, __ractx.v14 = json.Marshal(__ractx.v2)
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Cond33() bool {
	return __ractx.v14 != nil
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Then34() {
	{
		__ractx.t1 = ""
		panic(_rab6c1ee15Return)
	}
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15If32() {
	if __ractx._rab6c1ee15Cond33() {
		__ractx._rab6c1ee15Then34()
	}
}
func (__ractx *_rab6c1ee15Ctx) execute() {
	__ractx._rab6c1ee15Step1()
	__ractx._rab6c1ee15If2()
	__ractx._rab6c1ee15If6()
	__ractx._rab6c1ee15If10()
	__ractx._rab6c1ee15If20()
	__ractx._rab6c1ee15If24()
	__ractx._rab6c1ee15If28()
	__ractx._rab6c1ee15Step31()
	__ractx._rab6c1ee15If32()
	{
		__ractx.t1 = string(__ractx.v13)
		panic(_rab6c1ee15Return)
	}
}

var _rab6c1ee15Return = &struct{}{}
