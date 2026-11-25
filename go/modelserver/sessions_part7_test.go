package modelserver_test

import (
	"net/http"
	"reassay/modelserver"
)

func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen80() {
	__ractx._rac5b2cbfdStep81()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf78() {
	if __ractx._rac5b2cbfdCond79() {
		__ractx._rac5b2cbfdThen80()
	}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep82() {
	__ractx.v6, __ractx.v7 = postJSON(__ractx.v0, __ractx.v3,
		__ractx.v4, "/v1/sessions/"+__ractx.v5.ID+"/kill", map[string]any{"reason": "done"})
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond84() bool {
	return __ractx.v6.StatusCode != http.StatusOK
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep86() {
	__ractx.v0.Fatalf("kill status %d: %s", __ractx.v6.StatusCode, __ractx.v7)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen85() {
	__ractx._rac5b2cbfdStep86()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf83() {
	if __ractx._rac5b2cbfdCond84() {
		__ractx._rac5b2cbfdThen85()
	}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep87() {
	__ractx.v6, __ractx.v7 = postJSON(__ractx.v0, __ractx.v3,
		__ractx.v4, "/v1/sessions/"+__ractx.v5.ID+"/append",
		map[string]any{"events": []any{map[string]any{"type": "message", "role": "user", "content": "too late"}}})
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond89() bool {
	return __ractx.v6.StatusCode != http.StatusConflict
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep91() {
	__ractx.v0.Fatalf("append after kill status %d: %s", __ractx.v6.StatusCode, __ractx.v7)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen90() {
	__ractx._rac5b2cbfdStep91()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf88() {
	if __ractx._rac5b2cbfdCond89() {
		__ractx._rac5b2cbfdThen90()
	}
}
func (__ractx *_rac5b2cbfdCtx) execute() {
	__ractx._rac5b2cbfdStep1()
	__ractx._rac5b2cbfdStep2()
	__ractx._rac5b2cbfdStep3()
	__ractx._rac5b2cbfdStep4()
	__ractx._rac5b2cbfdIf5()
	__ractx._rac5b2cbfdStep9()
	__ractx._rac5b2cbfdStep10()
	__ractx._rac5b2cbfdIf11()
	{
		__ractx.v9 = *new(modelserver.ChatResponse)
	}
	__ractx._rac5b2cbfdIf15()
	__ractx._rac5b2cbfdIf20()
	__ractx._rac5b2cbfdStep24()
	__ractx._rac5b2cbfdIf25()
	__ractx._rac5b2cbfdIf29()
	__ractx._rac5b2cbfdIf34()
	__ractx._rac5b2cbfdStep38()
	__ractx._rac5b2cbfdIf39()
	{
		__ractx.v12 = *new(modelserver.SessionView)
	}
	__ractx._rac5b2cbfdIf43()
	__ractx._rac5b2cbfdIf48()
	__ractx._rac5b2cbfdStep52()
	__ractx._rac5b2cbfdStep53()
	__ractx._rac5b2cbfdRange54()
	__ractx._rac5b2cbfdIf69()
	__ractx._rac5b2cbfdStep73()
	__ractx._rac5b2cbfdIf74()
	__ractx._rac5b2cbfdIf78()
	__ractx._rac5b2cbfdStep82()
	__ractx._rac5b2cbfdIf83()
	__ractx._rac5b2cbfdStep87()
	__ractx._rac5b2cbfdIf88()
}

var _rac5b2cbfdReturn = &struct{}{}

type _rac5b2cbfdLoop struct {
	id        int
	breakLoop bool
}
