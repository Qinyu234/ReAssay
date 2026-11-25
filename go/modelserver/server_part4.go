package modelserver

import (
	"net/http"
	"reassay/localtoken"
)

func (s *Server) Root() string {
	return s.root
}
func (s *Server) require(w http.ResponseWriter, r *http.Request) (result1 bool) {
	__ractx := &_ra689ea89fCtx{v0: s, v1: w, v2: r}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra689ea89fRecoverReturn(value)
	}()
	defer func() {
		_ra689ea89fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra689ea89fCtx struct {
	v0     *Server
	v1     http.ResponseWriter
	v2     *http.Request
	t3     bool
	defers []func()
}

func (__ractx *_ra689ea89fCtx) _ra689ea89fCond2() bool {
	return __ractx.v2.Method != http.MethodGet && __ractx.v2.Method != http.MethodPost
}
func (__ractx *_ra689ea89fCtx) _ra689ea89fStep4() {
	writeError(__ractx.v1, http.StatusMethodNotAllowed, "accepts GET and POST only")
}
func (__ractx *_ra689ea89fCtx) _ra689ea89fThen3() {
	__ractx._ra689ea89fStep4()
	{
		__ractx.t3 = false
		panic(_ra689ea89fReturn)
	}
}
func (__ractx *_ra689ea89fCtx) _ra689ea89fIf1() {
	if __ractx._ra689ea89fCond2() {
		__ractx._ra689ea89fThen3()
	}
}
func (__ractx *_ra689ea89fCtx) _ra689ea89fCond6() bool {
	return !localtoken.Check(__ractx.v2, __ractx.v0.token)
}
func (__ractx *_ra689ea89fCtx) _ra689ea89fStep8() {
	writeError(__ractx.v1, http.StatusUnauthorized, "Authorization: Bearer <token> is required")
}
func (__ractx *_ra689ea89fCtx) _ra689ea89fThen7() {
	__ractx._ra689ea89fStep8()
	{
		__ractx.t3 = false
		panic(_ra689ea89fReturn)
	}
}
func (__ractx *_ra689ea89fCtx) _ra689ea89fIf5() {
	if __ractx._ra689ea89fCond6() {
		__ractx._ra689ea89fThen7()
	}
}
func (__ractx *_ra689ea89fCtx) execute() {
	__ractx._ra689ea89fIf1()
	__ractx._ra689ea89fIf5()
	{
		__ractx.t3 = true
		panic(_ra689ea89fReturn)
	}
}

var _ra689ea89fReturn = &struct{}{}

type _ra689ea89fLoop struct {
	id        int
	breakLoop bool
}

func _ra689ea89fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra689ea89fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra689ea89fReturn {
		panic(value)
	}
}
func _ra689ea89fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra689ea89fRecoverLoop(id, recover())
	}()
	fn()
	return
}
