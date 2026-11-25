package agent

import "strings"

func (__ractx *_ra2e40c336Ctx) _ra2e40c336Step26() {
	__ractx.v8, _ = __ractx.v7[1].(map[string]any)
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Cond28() bool {
	return __ractx.v8["role"] != "assistant"
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Step30() {
	__ractx.v0.Fatalf("message 2 should be assistant: %v", __ractx.v8)
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Then29() {
	__ractx._ra2e40c336Step30()
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336If27() {
	if __ractx._ra2e40c336Cond28() {
		__ractx._ra2e40c336Then29()
	}
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Cond32() bool {
	return !__ractx.v9
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336IfInit33() {
	_, __ractx.v9 = __ractx.v8["tool_calls"]
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Step35() {
	__ractx.v0.Fatal("assistant message is missing tool_calls")
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Then34() {
	__ractx._ra2e40c336Step35()
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336If31() {
	__ractx._ra2e40c336IfInit33()
	if __ractx._ra2e40c336Cond32() {
		__ractx._ra2e40c336Then34()
	}
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Step36() {
	__ractx.v10, _ = __ractx.v7[2].(map[string]any)
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Cond38() bool {
	return __ractx.v10["role"] != "tool" || __ractx.v10["tool_call_id"] != "call_1"
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Step40() {
	__ractx.v0.Fatalf("message 3 should be this call's result: %v", __ractx.v10)
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Then39() {
	__ractx._ra2e40c336Step40()
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336If37() {
	if __ractx._ra2e40c336Cond38() {
		__ractx._ra2e40c336Then39()
	}
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Cond42() bool {
	return !strings.Contains(__ractx.v10["content"].(string), "hi")
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Step44() {
	__ractx.v0.Fatalf("result should contain output: %v", __ractx.v10["content"])
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Then43() {
	__ractx._ra2e40c336Step44()
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336If41() {
	if __ractx._ra2e40c336Cond42() {
		__ractx._ra2e40c336Then43()
	}
}
func (__ractx *_ra2e40c336Ctx) execute() {
	__ractx._ra2e40c336Step1()
	__ractx._ra2e40c336Step2()
	__ractx._ra2e40c336Step3()
	__ractx._ra2e40c336Step4()
	__ractx._ra2e40c336If5()
	__ractx._ra2e40c336If9()
	__ractx._ra2e40c336If13()
	__ractx._ra2e40c336If17()
	__ractx._ra2e40c336Step21()
	__ractx._ra2e40c336If22()
	__ractx._ra2e40c336Step26()
	__ractx._ra2e40c336If27()
	__ractx._ra2e40c336If31()
	__ractx._ra2e40c336Step36()
	__ractx._ra2e40c336If37()
	__ractx._ra2e40c336If41()
}

var _ra2e40c336Return = &struct{}{}
