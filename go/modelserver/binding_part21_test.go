package modelserver_test

import (
	"encoding/json"
	"net/http"
	"reassay/configuration"
	"reassay/modelserver"
)

func (__ractx *_raa9c8d32eCtx) _raa9c8d32eIf12() {
	if __ractx._raa9c8d32eCond13() {
		__ractx._raa9c8d32eThen14()
	}
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eStep16() {
	__ractx.v10, __ractx.v8 = configuration.Digest(__ractx.v9)
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eCond18() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eStep20() {
	__ractx.v0.Fatalf("compute digest: %v", __ractx.v8)
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eThen19() {
	__ractx._raa9c8d32eStep20()
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eIf17() {
	if __ractx._raa9c8d32eCond18() {
		__ractx._raa9c8d32eThen19()
	}
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eStep21() {
	__ractx.v11 = map[string]any{"id": modelserver.NewRequestID(),
		"configuration": map[string]any{"id": __ractx.v4, "revision": 2,
			"digest": __ractx.v10}, "messages": []any{map[string]any{"role": "user", "text": "hello"}}}
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eStep22() {
	__ractx.v12, __ractx.v13 = postJSON(__ractx.v0, __ractx.v6, __ractx.v5.Token(), "/v1/chat", __ractx.v11)
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eCond24() bool {
	return __ractx.v12.StatusCode != http.StatusOK
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eStep26() {
	__ractx.v0.Fatalf("status code %d, want 200: %s", __ractx.v12.StatusCode, __ractx.v13)
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eThen25() {
	__ractx._raa9c8d32eStep26()
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eIf23() {
	if __ractx._raa9c8d32eCond24() {
		__ractx._raa9c8d32eThen25()
	}
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eCond28() bool {
	return __ractx.v15 != nil
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eIfInit29() {
	__ractx.v15 = json.Unmarshal(__ractx.v13, &__ractx.v14)
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eStep31() {
	__ractx.v0.Fatalf("cannot decode the response: %v (%s)", __ractx.v15, __ractx.v13)
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eThen30() {
	__ractx._raa9c8d32eStep31()
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eIf27() {
	__ractx._raa9c8d32eIfInit29()
	if __ractx._raa9c8d32eCond28() {
		__ractx._raa9c8d32eThen30()
	}
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eCond33() bool {
	return _raAny(func() bool {
		return __ractx.v14.Configuration == nil
	}, func() bool {
		return __ractx.v14.Configuration.ID !=
			__ractx.v4
	}, func() bool {
		return __ractx.v14.Configuration.Revision != 2
	}, func() bool {
		return __ractx.v14.Configuration.Digest != __ractx.v10
	})
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eStep35() {
	__ractx.v0.Fatalf("echoed configuration = %+v, want revision 2", __ractx.v14.Configuration)
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eThen34() {
	__ractx._raa9c8d32eStep35()
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eIf32() {
	if __ractx._raa9c8d32eCond33() {
		__ractx._raa9c8d32eThen34()
	}
}
