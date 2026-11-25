package modelserver

import (
	"net/http"
	"reassay/store"
)

type _ra48525089Ctx struct {
	v0     *Server
	v1     http.ResponseWriter
	v2     *http.Request
	v3     KillSessionRequest
	v4     error
	v5     string
	v6     func()
	v7     *store.Session
	v8     error
	v9     error
	defers []func()
}

func (__ractx *_ra48525089Ctx) _ra48525089Cond2() bool {
	return !__ractx.v0.require(__ractx.v1, __ractx.v2)
}
func (__ractx *_ra48525089Ctx) _ra48525089Then3() {
	{
		panic(_ra48525089Return)
	}
}
func (__ractx *_ra48525089Ctx) _ra48525089If1() {
	if __ractx._ra48525089Cond2() {
		__ractx._ra48525089Then3()
	}
}
func (__ractx *_ra48525089Ctx) _ra48525089Cond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra48525089Ctx) _ra48525089IfInit6() {
	__ractx.v4 = decodeJSON(__ractx.v2, &__ractx.v3)
}
func (__ractx *_ra48525089Ctx) _ra48525089Step8() {
	writeServiceError(__ractx.v1, __ractx.v4)
}
func (__ractx *_ra48525089Ctx) _ra48525089Then7() {
	__ractx._ra48525089Step8()
	{
		panic(_ra48525089Return)
	}
}
func (__ractx *_ra48525089Ctx) _ra48525089If4() {
	__ractx._ra48525089IfInit6()
	if __ractx._ra48525089Cond5() {
		__ractx._ra48525089Then7()
	}
}
func (__ractx *_ra48525089Ctx) _ra48525089Step9() {
	__ractx.v5 = __ractx.v2.PathValue("id")
}
func (__ractx *_ra48525089Ctx) _ra48525089Step10() {
	__ractx.v6 = __ractx.v0.locks.acquire(__ractx.v5)
}
func (__ractx *_ra48525089Ctx) _ra48525089Step11() {
	__ractx.v7, __ractx.v8 = __ractx.v0.sessions.Load(__ractx.v5)
}
func (__ractx *_ra48525089Ctx) _ra48525089Cond13() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra48525089Ctx) _ra48525089Step15() {
	writeServiceError(__ractx.v1, storeError(__ractx.v8))
}
func (__ractx *_ra48525089Ctx) _ra48525089Then14() {
	__ractx._ra48525089Step15()
	{
		panic(_ra48525089Return)
	}
}
func (__ractx *_ra48525089Ctx) _ra48525089If12() {
	if __ractx._ra48525089Cond13() {
		__ractx._ra48525089Then14()
	}
}
func (__ractx *_ra48525089Ctx) _ra48525089Cond17() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra48525089Ctx) _ra48525089IfInit18() {
	__ractx.v9 = __ractx.v7.Kill(__ractx.v3.Reason)
}
func (__ractx *_ra48525089Ctx) _ra48525089Step20() {
	writeServiceError(__ractx.v1, storeError(__ractx.v9))
}
func (__ractx *_ra48525089Ctx) _ra48525089Then19() {
	__ractx._ra48525089Step20()
	{
		panic(_ra48525089Return)
	}
}
