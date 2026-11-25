package telemetry

import (
	"fmt"
	"net/url"
	"strings"
)

func (__ractx *_ra83719a04Ctx) _ra83719a04If15() {
	if __ractx._ra83719a04Cond16() {
		__ractx._ra83719a04Then17()
	}
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Cond20() bool {
	return __ractx.v5 != ""
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Case23() bool {
	return __ractx.t9 == "http/json"
}
func (__ractx *_ra83719a04Ctx) _ra83719a04CaseBody24() {
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Case25() bool {
	return __ractx.t9 == "grpc"
}
func (__ractx *_ra83719a04Ctx) _ra83719a04CaseBody26() {
	{
		__ractx.t1 = otlpConfig{disabled: "OTLP protocol grpc is not supported: only OTLP/HTTP JSON is implemented"}
		panic(_ra83719a04Return)
	}
}
func (__ractx *_ra83719a04Ctx) _ra83719a04SwitchDefault27() {
	{
		__ractx.t1 = otlpConfig{disabled: fmt.
			Sprintf("OTLP protocol %q is not supported: only OTLP/HTTP JSON is implemented", __ractx.v5)}
		panic(_ra83719a04Return)
	}
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Case28() {
	if __ractx._ra83719a04Case25() {
		__ractx._ra83719a04CaseBody26()
		return
	} else {
		__ractx._ra83719a04SwitchDefault27()
	}
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Case29() {
	if __ractx._ra83719a04Case23() {
		__ractx._ra83719a04CaseBody24()
		return
	} else {
		__ractx._ra83719a04Case28()
	}
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Switch22() {
	__ractx.t9 = strings.ToLower(__ractx.v5)
	__ractx._ra83719a04Case29()
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Then21() {
	__ractx._ra83719a04Switch22()
}
func (__ractx *_ra83719a04Ctx) _ra83719a04If19() {
	if __ractx._ra83719a04Cond20() {
		__ractx._ra83719a04Then21()
	}
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Step30() {
	__ractx.v6, __ractx.v7 = url.Parse(__ractx.v3)
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Cond32() bool {
	return _raAny(func() bool {
		return __ractx.v7 != nil
	}, func() bool {
		return __ractx.v6.Host == ""
	}, func() bool {
		return (__ractx.v6.Scheme != "http" && __ractx.v6.Scheme != "https")
	})
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Then33() {
	{
		__ractx.t1 = otlpConfig{disabled: "OTLP endpoint is not a valid HTTP(S) URL"}
		panic(_ra83719a04Return)
	}
}
func (__ractx *_ra83719a04Ctx) _ra83719a04If31() {
	if __ractx._ra83719a04Cond32() {
		__ractx._ra83719a04Then33()
	}
}
func (__ractx *_ra83719a04Ctx) execute() {
	__ractx._ra83719a04If1()
	__ractx._ra83719a04Step5()
	__ractx._ra83719a04If6()
	__ractx._ra83719a04Step9()
	__ractx._ra83719a04If10()
	__ractx._ra83719a04Step14()
	__ractx._ra83719a04If15()
	__ractx._ra83719a04If19()
	__ractx._ra83719a04Step30()
	__ractx._ra83719a04If31()
	{
		__ractx.t1 = otlpConfig{endpoint: __ractx.v3, headers: __ractx.v2}
		panic(_ra83719a04Return)
	}
}
