package telemetry

import "strings"

func (__ractx *_raafa9f227Ctx) _raafa9f227IfInit13() {
	__ractx.v6 = __ractx.v3.Close()
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Step15() {
	__ractx.v0.Fatalf("Close should not fail because the remote failed: %v", __ractx.v6)
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Then14() {
	__ractx._raafa9f227Step15()
}
func (__ractx *_raafa9f227Ctx) _raafa9f227If11() {
	__ractx._raafa9f227IfInit13()
	if __ractx._raafa9f227Cond12() {
		__ractx._raafa9f227Then14()
	}
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Step16() {
	_ = waitForOTLPRequest(__ractx.v0, __ractx.v2)
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Cond18() bool {
	return __ractx.v3.LastError() == "" || !strings.Contains(__ractx.v3.LastError(), "503")
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Step20() {
	__ractx.v0.Fatalf("LastError = %q, want it to contain 503", __ractx.v3.LastError())
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Then19() {
	__ractx._raafa9f227Step20()
}
func (__ractx *_raafa9f227Ctx) _raafa9f227If17() {
	if __ractx._raafa9f227Cond18() {
		__ractx._raafa9f227Then19()
	}
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Step21() {
	__ractx.v7 = recordsByName(__ractx.v0, __ractx.v3.Path())
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Cond23() bool {
	return len(__ractx.v7) != 1
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Step25() {
	__ractx.v0.Fatalf("local JSONL line count = %d, want 1", len(__ractx.v7))
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Then24() {
	__ractx._raafa9f227Step25()
}
func (__ractx *_raafa9f227Ctx) _raafa9f227If22() {
	if __ractx._raafa9f227Cond23() {
		__ractx._raafa9f227Then24()
	}
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Cond27() bool {
	return !__ractx.v8
}
func (__ractx *_raafa9f227Ctx) _raafa9f227IfInit28() {
	_, __ractx.v8 = __ractx.v7["model.chat"]
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Step30() {
	__ractx.v0.Fatalf("local output is missing model.chat: %+v", __ractx.v7)
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Then29() {
	__ractx._raafa9f227Step30()
}
func (__ractx *_raafa9f227Ctx) _raafa9f227If26() {
	__ractx._raafa9f227IfInit28()
	if __ractx._raafa9f227Cond27() {
		__ractx._raafa9f227Then29()
	}
}
func (__ractx *_raafa9f227Ctx) execute() {
	__ractx._raafa9f227Step1()
	__ractx._raafa9f227Step2()
	__ractx._raafa9f227Step3()
	__ractx._raafa9f227Step4()
	__ractx._raafa9f227If5()
	__ractx._raafa9f227Step9()
	__ractx._raafa9f227Step10()
	__ractx._raafa9f227If11()
	__ractx._raafa9f227Step16()
	__ractx._raafa9f227If17()
	__ractx._raafa9f227Step21()
	__ractx._raafa9f227If22()
	__ractx._raafa9f227If26()
}

var _raafa9f227Return = &struct{}{}
