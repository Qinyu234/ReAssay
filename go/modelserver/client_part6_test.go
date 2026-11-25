package modelserver_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reassay/modelserver"
	"strings"
	"testing"
)

func TestClientErrorCarriesStatusAndErrorField(t *testing.T) {
	__ractx := &_ra80b7fc73Ctx{v0: t}
	defer func() {
		value := recover()
		_ra80b7fc73RecoverReturn(value)
	}()
	defer func() {
		_ra80b7fc73RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra80b7fc73Ctx struct {
	v0     *testing.T
	v1     string
	v2     *httptest.Server
	v3     *modelserver.Client
	v4     *modelserver.ChatResponse
	v5     error
	v6     string
	defers []func()
}

func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Step1() {
	__ractx.v1 = strings.Repeat("x", 500)
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Step2() {
	__ractx.v2 = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "model service is down: " + __ractx.v1})
	}))
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Step3() {
	__ractx.v0.Cleanup(__ractx.v2.Close)
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Step4() {
	__ractx.v3 = &modelserver.Client{BaseURL: __ractx.v2.URL, HTTP: __ractx.v2.Client()}
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Step5() {
	__ractx.v4, __ractx.v5 = __ractx.v3.Chat(context.Background(),
		modelserver.ChatRequest{ID: modelserver.NewRequestID(),
			Provider: "x", Model: "y", Messages: []modelserver.Message{{Role: "user", Text: "hi"}}})
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Cond7() bool {
	return __ractx.v5 == nil
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Step9() {
	__ractx.v0.Fatal("502 should report an error")
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Then8() {
	__ractx._ra80b7fc73Step9()
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73If6() {
	if __ractx._ra80b7fc73Cond7() {
		__ractx._ra80b7fc73Then8()
	}
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Cond11() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Step13() {
	__ractx.v0.Fatalf("no partial receipt should be returned on error: %+v", __ractx.v4)
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Then12() {
	__ractx._ra80b7fc73Step13()
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73If10() {
	if __ractx._ra80b7fc73Cond11() {
		__ractx._ra80b7fc73Then12()
	}
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Step14() {
	__ractx.v6 = __ractx.v5.Error()
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Cond16() bool {
	return !strings.Contains(__ractx.v6, "502")
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Step18() {
	__ractx.v0.Fatalf("the error does not contain the status code: %s", __ractx.v6)
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Then17() {
	__ractx._ra80b7fc73Step18()
}
