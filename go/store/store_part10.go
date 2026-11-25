package store

import (
	"context"
	"database/sql"
	"time"
)

func _raae3466cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raae3466cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raae3466cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raae3466cLoop)
	if !_raae3466cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raae3466cLoopMatches(signal _raae3466cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raae3466cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raae3466cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Store) Create(cwd, provider, model string) (*Session, error) {
	if err := validateSession(provider, model); err != nil {
		return nil, err
	}
	return s.insertSession(cwd, provider, model)
}

type sessionMeta struct {
	parent string
	root   string
	depth  int
	kind   string
}

func (s *Store) insertSession(cwd, provider, model string) (*Session, error) {
	meta := sessionMeta{kind: "root"}
	return s.insertSessionWithMeta(cwd, provider, model, &meta, nil)
}
func (s *Store) insertSessionWithMeta(cwd, provider, model string,
	meta *sessionMeta, prepare func(context.Context, *sql.Tx) error) (result1 *Session, result2 error) {
	__ractx := &_raf193205fCtx{v0: s, v1: cwd, v2: provider, v3: model, v4: meta, v5: prepare}
	defer func() {
		value := recover()
		result1 = __ractx.t6
		result2 = __ractx.t7
		_raf193205fRecoverReturn(value)
	}()
	defer func() {
		_raf193205fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf193205fCtx struct {
	v0     *Store
	v1     string
	v2     string
	v3     string
	v4     *sessionMeta
	v5     func(context.Context, *sql.Tx) error
	t6     *Session
	t7     error
	v8     string
	v9     int64
	v10    int
	v11    string
	v12    error
	v13    *Session
	defers []func()
}

func (__ractx *_raf193205fCtx) _raf193205fStep1() {
	__ractx.v8 = ProjectKey(__ractx.v1)
}
func (__ractx *_raf193205fCtx) _raf193205fStep2() {
	__ractx.v9 = time.Now().UnixMilli()
}
func (__ractx *_raf193205fCtx) _raf193205fInit4() {
	__ractx.v10 = 0
}
