package llm

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func _ra3acacb3dLoopMatches(signal _ra3acacb3dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3acacb3dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3acacb3dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestErrorStatusCarriesBody(t *testing.T) {
	srv, _ := fake(t, `{"error":{"message":"insufficient balance"}}`)
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusPaymentRequired)
		io.WriteString(w, `{"error":{"message":"insufficient balance"}}`)
	})
	register(t, "test-402", srv.URL, OpenAIChat, authBearer)
	_, err := Call(context.Background(), client(),
		Request{Provider: "test-402", Model: "m", Messages: []Message{{Role: "user", Text: "x"}}})
	if err == nil || !strings.Contains(err.Error(), "insufficient balance") {
		t.Fatalf("the error should include the vendor's original message, got %v", err)
	}
}
func TestMissingKeyIsReported(t *testing.T) {
	srv, _ := fake(t, `{}`)
	register(t, "test-nokey", srv.URL, OpenAIChat, authBearer)
	Vendors["test-nokey"] = Vendor{BaseURL: srv.URL, Wire: OpenAIChat, Auth: authBearer, Env: "REASSAY_NO_SUCH_ENV"}
	c := &Client{HTTP: http.DefaultClient}
	_, err := Call(context.Background(), c, Request{Provider: "test-nokey",
		Model: "m", Messages: []Message{{Role: "user", Text: "x"}}})
	if err == nil || !strings.Contains(err.Error(), "REASSAY_NO_SUCH_ENV") {
		t.Fatalf("the error should say which environment variable is missing, got %v", err)
	}
}
func TestUnknownProviderIsRefused(t *testing.T) {
	_, err := Call(context.Background(), client(),
		Request{Provider: "missing-vendor", Model: "m", Messages: []Message{{Role: "user", Text: "x"}}})
	if err == nil {
		t.Fatal("an unknown provider was accepted")
	}
}
func TestHTTPProviderUsesOpenAIChat(t *testing.T) {
	__ractx := &_ra9cc0d9f4Ctx{v0: t}
	defer func() {
		value := recover()
		_ra9cc0d9f4RecoverReturn(value)
	}()
	defer func() {
		_ra9cc0d9f4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra9cc0d9f4Ctx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     *capture
	v3     *Response
	v4     error
	defers []func()
}

func (__ractx *_ra9cc0d9f4Ctx) _ra9cc0d9f4Step1() {
	__ractx.v1, __ractx.v2 = fake(__ractx.v0, `{"model":"local","choices":[{"message":{"content":"ok"}}],"usage":{}}`)
}
func (__ractx *_ra9cc0d9f4Ctx) _ra9cc0d9f4Step2() {
	__ractx.v3, __ractx.v4 = Call(context.Background(), client(),
		Request{Provider: __ractx.v1.URL, Model: "local", Messages: []Message{{Role: "user", Text: "x"}}})
}
func (__ractx *_ra9cc0d9f4Ctx) _ra9cc0d9f4Cond4() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra9cc0d9f4Ctx) _ra9cc0d9f4Step6() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra9cc0d9f4Ctx) _ra9cc0d9f4Then5() {
	__ractx._ra9cc0d9f4Step6()
}
