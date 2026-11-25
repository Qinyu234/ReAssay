package llm

import (
	"fmt"
	"reassay/telemetry"
)

func (__ractx *_raa38b95f2Ctx) _raa38b95f2Step38() {
	__ractx.v12.Header.Set("x-api-key", __ractx.v13)
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Step39() {
	__ractx.v12.Header.Set("anthropic-version", "2023-06-01")
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2CaseBody37() {
	__ractx._raa38b95f2Step38()
	__ractx._raa38b95f2Step39()
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Case40() bool {
	return __ractx.t15 == authGoogle
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Step42() {
	__ractx.v12.Header.Set("x-goog-api-key", __ractx.v13)
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2CaseBody41() {
	__ractx._raa38b95f2Step42()
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2SwitchDefault43() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = Vendor{}, nil, fmt.Errorf("unknown auth method %q", __ractx.v7.Auth)
		panic(_raa38b95f2Return)
	}
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Case44() {
	if __ractx._raa38b95f2Case40() {
		__ractx._raa38b95f2CaseBody41()
		return
	} else {
		__ractx._raa38b95f2SwitchDefault43()
	}
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Case45() {
	if __ractx._raa38b95f2Case36() {
		__ractx._raa38b95f2CaseBody37()
		return
	} else {
		__ractx._raa38b95f2Case44()
	}
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Case46() {
	if __ractx._raa38b95f2Case33() {
		__ractx._raa38b95f2CaseBody34()
		return
	} else {
		__ractx._raa38b95f2Case45()
	}
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Switch32() {
	__ractx.t15 = __ractx.v7.Auth
	__ractx._raa38b95f2Case46()
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Step47() {
	telemetry.From(__ractx.v0).Inject(__ractx.v0, __ractx.v12.Header)
}
func (__ractx *_raa38b95f2Ctx) execute() {
	__ractx._raa38b95f2If1()
	__ractx._raa38b95f2If5()
	__ractx._raa38b95f2If8()
	__ractx._raa38b95f2Step11()
	__ractx._raa38b95f2If12()
	__ractx._raa38b95f2Step15()
	__ractx._raa38b95f2If16()
	__ractx._raa38b95f2Step19()
	__ractx._raa38b95f2If20()
	__ractx._raa38b95f2Step23()
	__ractx._raa38b95f2If24()
	__ractx._raa38b95f2Step28()
	__ractx._raa38b95f2If29()
	__ractx._raa38b95f2Switch32()
	__ractx._raa38b95f2Step47()
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = __ractx.v7, __ractx.v12, nil
		panic(_raa38b95f2Return)
	}
}

var _raa38b95f2Return = &struct{}{}

type _raa38b95f2Loop struct {
	id        int
	breakLoop bool
}

func _raa38b95f2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
