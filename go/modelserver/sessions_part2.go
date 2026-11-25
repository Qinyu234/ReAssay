package modelserver

import (
	"net/http"
	"reassay/store"
)

type _ra411d9efeLoop struct {
	id        int
	breakLoop bool
}

func _ra411d9efeRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra411d9efeRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra411d9efeReturn {
		panic(value)
	}
}
func _ra411d9efeRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra411d9efeRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra411d9efeRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra411d9efeLoop)
	if !_ra411d9efeLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra411d9efeLoopMatches(signal _ra411d9efeLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra411d9efeAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra411d9efeAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Server) handleSessionRead(w http.ResponseWriter, r *http.Request) {
	if !s.require(w, r) {
		return
	}
	session, err := s.sessions.Load(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, storeError(err))
		return
	}
	writeJSON(w, http.StatusOK, viewSession(session))
}
func (s *Server) handleSessionSearch(w http.ResponseWriter, r *http.Request) {
	__ractx := &_rab40f9dd9Ctx{v0: s, v1: w, v2: r}
	defer func() {
		value := recover()
		_rab40f9dd9RecoverReturn(value)
	}()
	defer func() {
		_rab40f9dd9RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab40f9dd9Ctx struct {
	v0     *Server
	v1     http.ResponseWriter
	v2     *http.Request
	v3     int
	v4     error
	v5     []*store.Session
	v6     []SessionSummary
	v7     *store.Session
	defers []func()
	t9     []*store.Session
}

func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9Cond2() bool {
	return !__ractx.v0.require(__ractx.v1, __ractx.v2)
}
func (__ractx *_rab40f9dd9Ctx) _rab40f9dd9Then3() {
	{
		panic(_rab40f9dd9Return)
	}
}
