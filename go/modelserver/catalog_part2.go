package modelserver

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func (__ractx *_ra2a53b042Ctx) _ra2a53b042Step17() {
	writeError(__ractx.v1, http.StatusRequestEntityTooLarge,
		fmt.Sprintf("request body exceeds %d bytes; this is not a normal call", maxBody))
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Then16() {
	__ractx._ra2a53b042Step17()
	{
		panic(_ra2a53b042Return)
	}
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042If14() {
	if __ractx._ra2a53b042Cond15() {
		__ractx._ra2a53b042Then16()
	}
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Cond19() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042IfInit20() {
	__ractx.v6 = json.Unmarshal(__ractx.v3, &__ractx.v5)
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Step22() {
	writeError(__ractx.v1, http.StatusBadRequest, "request body is not valid JSON: "+__ractx.v6.Error())
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Then21() {
	__ractx._ra2a53b042Step22()
	{
		panic(_ra2a53b042Return)
	}
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042If18() {
	__ractx._ra2a53b042IfInit20()
	if __ractx._ra2a53b042Cond19() {
		__ractx._ra2a53b042Then21()
	}
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Cond24() bool {
	return __ractx.v5.Configuration == nil
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Step26() {
	writeError(__ractx.v1, http.StatusBadRequest,
		"missing configuration: the catalog only lists tools bound by the configuration")
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Then25() {
	__ractx._ra2a53b042Step26()
	{
		panic(_ra2a53b042Return)
	}
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042If23() {
	if __ractx._ra2a53b042Cond24() {
		__ractx._ra2a53b042Then25()
	}
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Step27() {
	__ractx.v7, __ractx.v8, __ractx.v4 = __ractx.v0.resolveConfiguration(__ractx.v5.Configuration)
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Cond29() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Step31() {
	writeBindingError(__ractx.v1, __ractx.v4)
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Then30() {
	__ractx._ra2a53b042Step31()
	{
		panic(_ra2a53b042Return)
	}
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042If28() {
	if __ractx._ra2a53b042Cond29() {
		__ractx._ra2a53b042Then30()
	}
}
func (__ractx *_ra2a53b042Ctx) _ra2a53b042Step32() {
	writeJSON(__ractx.v1, http.StatusOK, catalogResponse{Configuration: __ractx.v8,
		Tools: selectTools(__ractx.v5.Tools, __ractx.v7), Unavailable: unavailableTools(__ractx.v5.Tools, __ractx.v7)})
}
