package desktop

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
)

func (__ractx *_rad1cdafdcCtx) _rad1cdafdcCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rad1cdafdcCtx) _rad1cdafdcIfInit4() {
	__ractx.v2 = os.WriteFile(filepath.Join(__ractx.v1, "app.js"), []byte("export const ready = true;\n"), 0o644)
}
func (__ractx *_rad1cdafdcCtx) _rad1cdafdcStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_rad1cdafdcCtx) _rad1cdafdcThen5() {
	__ractx._rad1cdafdcStep6()
}
func (__ractx *_rad1cdafdcCtx) _rad1cdafdcIf2() {
	__ractx._rad1cdafdcIfInit4()
	if __ractx._rad1cdafdcCond3() {
		__ractx._rad1cdafdcThen5()
	}
}
func (__ractx *_rad1cdafdcCtx) _rad1cdafdcStep7() {
	__ractx.v3 = httptest.NewRecorder()
	Handler(__ractx.v1).ServeHTTP(__ractx.v3, httptest.NewRequest(http.MethodGet, "/app.js", nil))
}
func (__ractx *_rad1cdafdcCtx) _rad1cdafdcCond9() bool {
	return __ractx.v3.Code != http.StatusOK
}
func (__ractx *_rad1cdafdcCtx) _rad1cdafdcStep11() {
	__ractx.v0.Fatalf("GET /app.js = %d", __ractx.v3.Code)
}
func (__ractx *_rad1cdafdcCtx) _rad1cdafdcThen10() {
	__ractx._rad1cdafdcStep11()
}
func (__ractx *_rad1cdafdcCtx) _rad1cdafdcIf8() {
	if __ractx._rad1cdafdcCond9() {
		__ractx._rad1cdafdcThen10()
	}
}
func (__ractx *_rad1cdafdcCtx) _rad1cdafdcCond13() bool {
	return !strings.Contains(__ractx.v3.Header().Get("Content-Type"), "javascript")
}
func (__ractx *_rad1cdafdcCtx) _rad1cdafdcStep15() {
	__ractx.v0.Fatalf("Content-Type = %q", __ractx.v3.Header().Get("Content-Type"))
}
func (__ractx *_rad1cdafdcCtx) _rad1cdafdcThen14() {
	__ractx._rad1cdafdcStep15()
}
func (__ractx *_rad1cdafdcCtx) _rad1cdafdcIf12() {
	if __ractx._rad1cdafdcCond13() {
		__ractx._rad1cdafdcThen14()
	}
}
func (__ractx *_rad1cdafdcCtx) _rad1cdafdcCond17() bool {
	return __ractx.v3.Body.String() != "export const ready = true;\n"
}
func (__ractx *_rad1cdafdcCtx) _rad1cdafdcStep19() {
	__ractx.v0.Fatalf("body = %q", __ractx.v3.Body.String())
}
func (__ractx *_rad1cdafdcCtx) _rad1cdafdcThen18() {
	__ractx._rad1cdafdcStep19()
}
func (__ractx *_rad1cdafdcCtx) _rad1cdafdcIf16() {
	if __ractx._rad1cdafdcCond17() {
		__ractx._rad1cdafdcThen18()
	}
}
func (__ractx *_rad1cdafdcCtx) execute() {
	__ractx._rad1cdafdcStep1()
	__ractx._rad1cdafdcIf2()
	__ractx._rad1cdafdcStep7()
	__ractx._rad1cdafdcIf8()
	__ractx._rad1cdafdcIf12()
	__ractx._rad1cdafdcIf16()
}

var _rad1cdafdcReturn = &struct{}{}

type _rad1cdafdcLoop struct {
	id        int
	breakLoop bool
}
