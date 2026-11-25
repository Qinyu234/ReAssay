package modelserver_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reassay/modelserver"
	"testing"
)

func createTestSession(t *testing.T, front *httptest.Server, token, provider string) modelserver.SessionSummary {
	t.Helper()
	response, raw := postJSON(t, front, token, "/v1/sessions",
		map[string]any{"cwd": "/work/project", "provider": provider, "model": "fake-1"})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create status %d: %s", response.StatusCode, raw)
	}
	var summary modelserver.SessionSummary
	if err := json.Unmarshal(raw, &summary); err != nil {
		t.Fatal(err)
	}
	return summary
}
func TestSessionSixPrimitiveFlow(t *testing.T) {
	__ractx := &_rac5b2cbfdCtx{v0: t}
	defer func() {
		value := recover()
		_rac5b2cbfdRecoverReturn(value)
	}()
	defer func() {
		_rac5b2cbfdRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac5b2cbfdCtx struct {
	v0     *testing.T
	v1     *modelserver.Server
	v2     *fakeVendor
	v3     *httptest.Server
	v4     string
	v5     modelserver.SessionSummary
	v6     *http.Response
	v7     []byte
	v8     map[string]any
	v9     modelserver.ChatResponse
	v10    error
	v11    error
	v12    modelserver.SessionView
	v13    error
	v14    int
	v15    int
	v16    modelserver.SessionEvent
	defers []func()
	t18    []modelserver.SessionEvent
}

func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newServer(__ractx.v0, 2)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep2() {
	__ractx.v4 = __ractx.v1.Token()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep3() {
	__ractx.v5 = createTestSession(__ractx.v0, __ractx.v3, __ractx.v4, __ractx.v2.URL())
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep4() {
	__ractx.v6, __ractx.v7 = postJSON(__ractx.v0, __ractx.v3,
		__ractx.v4, "/v1/sessions/"+__ractx.v5.ID+"/append",
		map[string]any{"events": []any{map[string]any{"type": "message",
			"dir": "out", "role": "user", "content": "inspect the scheduler"}}})
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond6() bool {
	return __ractx.v6.StatusCode != http.StatusOK
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep8() {
	__ractx.v0.Fatalf("append status %d: %s", __ractx.v6.StatusCode, __ractx.v7)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen7() {
	__ractx._rac5b2cbfdStep8()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf5() {
	if __ractx._rac5b2cbfdCond6() {
		__ractx._rac5b2cbfdThen7()
	}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep9() {
	__ractx.v8 = map[string]any{"id": "send-1", "system": "You are a careful engineer.", "prompt": "continue"}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep10() {
	__ractx.v6, __ractx.v7 = postJSON(__ractx.v0, __ractx.v3,
		__ractx.v4, "/v1/sessions/"+__ractx.v5.ID+"/send", __ractx.v8)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond12() bool {
	return __ractx.v6.StatusCode != http.StatusOK
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep14() {
	__ractx.v0.Fatalf("send status %d: %s", __ractx.v6.StatusCode, __ractx.v7)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen13() {
	__ractx._rac5b2cbfdStep14()
}
