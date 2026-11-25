package modelserver_test

import (
	"encoding/json"
	"net/http"
)

func (__ractx *_ra2920185fCtx) _ra2920185fIf14() {
	if __ractx._ra2920185fCond15() {
		__ractx._ra2920185fThen16()
	}
}
func (__ractx *_ra2920185fCtx) _ra2920185fCond19() bool {
	return __ractx.v8.StatusCode != http.StatusOK
}
func (__ractx *_ra2920185fCtx) _ra2920185fStep21() {
	__ractx.v0.Fatalf("status code %d", __ractx.v8.StatusCode)
}
func (__ractx *_ra2920185fCtx) _ra2920185fThen20() {
	__ractx._ra2920185fStep21()
}
func (__ractx *_ra2920185fCtx) _ra2920185fIf18() {
	if __ractx._ra2920185fCond19() {
		__ractx._ra2920185fThen20()
	}
}
func (__ractx *_ra2920185fCtx) _ra2920185fCond23() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra2920185fCtx) _ra2920185fIfInit24() {
	__ractx.v10 = json.NewDecoder(__ractx.v8.Body).Decode(&__ractx.v9)
}
func (__ractx *_ra2920185fCtx) _ra2920185fStep26() {
	__ractx.v0.Fatalf("cannot decode the usage response: %v", __ractx.v10)
}
func (__ractx *_ra2920185fCtx) _ra2920185fThen25() {
	__ractx._ra2920185fStep26()
}
func (__ractx *_ra2920185fCtx) _ra2920185fIf22() {
	__ractx._ra2920185fIfInit24()
	if __ractx._ra2920185fCond23() {
		__ractx._ra2920185fThen25()
	}
}
func (__ractx *_ra2920185fCtx) _ra2920185fCond28() bool {
	return __ractx.v9.Requests == nil || *__ractx.v9.Requests != 1
}
func (__ractx *_ra2920185fCtx) _ra2920185fStep30() {
	__ractx.v0.Fatalf("requests = %v, want 1", __ractx.v9.Requests)
}
func (__ractx *_ra2920185fCtx) _ra2920185fThen29() {
	__ractx._ra2920185fStep30()
}
func (__ractx *_ra2920185fCtx) _ra2920185fIf27() {
	if __ractx._ra2920185fCond28() {
		__ractx._ra2920185fThen29()
	}
}
func (__ractx *_ra2920185fCtx) _ra2920185fCond32() bool {
	return len(__ractx.v9.Recent) != 1
}
func (__ractx *_ra2920185fCtx) _ra2920185fStep34() {
	__ractx.v0.Fatalf("recent length %d, want 1", len(__ractx.v9.Recent))
}
func (__ractx *_ra2920185fCtx) _ra2920185fThen33() {
	__ractx._ra2920185fStep34()
}
func (__ractx *_ra2920185fCtx) _ra2920185fIf31() {
	if __ractx._ra2920185fCond32() {
		__ractx._ra2920185fThen33()
	}
}
