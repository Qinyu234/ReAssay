package modelserver_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reassay/llm"
	"reassay/modelserver"
	"strings"
	"testing"
)

type _raafe7ace6Ctx struct {
	v0     *testing.T
	v1     *fakeVendor
	v2     string
	v3     *modelserver.Server
	v4     error
	v5     *httptest.Server
	v6     string
	v7     *http.Request
	v8     *http.Response
	v9     []byte
	v10    []modelTraceSpan
	v11    *modelTraceSpan
	v12    *modelTraceSpan
	v13    int
	v14    string
	v15    string
	v16    string
	v17    string
	v18    string
	v19    string
	v20    string
	v21    string
	v22    string
	v23    string
	v24    string
	v25    string
	v26    []string
	defers []func()
	t28    []modelTraceSpan
	t29    string
}

func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step1() {
	__ractx.v1 = newFakeVendor(__ractx.v0)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step2() {
	__ractx.v2 = __ractx.v0.TempDir()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step3() {
	__ractx.v3, __ractx.v4 = modelserver.New(modelserver.Config{Root: __ractx.v2,
		ConfigurationsPath: filepath.Join(__ractx.v2, "configurations.json"),
		Client: &llm.Client{HTTP: __ractx.v1.srv.Client(), Key: func(string) (string, error) {
			return "test-key", nil
		}}})
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step7() {
	__ractx.v0.Fatalf("start modelserver: %v", __ractx.v4)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then6() {
	__ractx._raafe7ace6Step7()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If4() {
	if __ractx._raafe7ace6Cond5() {
		__ractx._raafe7ace6Then6()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step8() {
	__ractx.v0.Cleanup(func() {
		_ = __ractx.v3.Close()
	})
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step9() {
	__ractx.v5 = httptest.NewServer(__ractx.v3.Handler())
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step10() {
	__ractx.v0.Cleanup(__ractx.v5.Close)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step11() {
	__ractx.v6 = chatBody("req-trace", __ractx.v1.URL(), "hello", false)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step12() {
	__ractx.v7, __ractx.v4 = http.NewRequest(http.MethodPost, __ractx.v5.URL+"/v1/chat", strings.NewReader(__ractx.v6))
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond14() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step16() {
	__ractx.v0.Fatalf("build request: %v", __ractx.v4)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then15() {
	__ractx._raafe7ace6Step16()
}
