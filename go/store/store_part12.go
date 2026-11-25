package store

import (
	"context"
	"database/sql"
)

func _raf193205fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf193205fReturn {
		panic(value)
	}
}
func _raf193205fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf193205fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf193205fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf193205fLoop)
	if !_raf193205fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf193205fLoopMatches(signal _raf193205fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf193205fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf193205fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}

type tryInsertSessionArgs struct {
	project  string
	cwd      string
	provider string
	model    string
	id       string
	now      int64
	meta     *sessionMeta
	prepare  func(context.Context,
		*sql.Tx) error
}

func (s *Store) tryInsertSession(args tryInsertSessionArgs) (result1 *Session, result2 error) {
	__ractx := &_ra36d3902Ctx{v0: s, v1: args.project, v2: args.cwd,
		v3: args.provider, v4: args.model, v5: args.id, v6: args.now, v7: args.meta, v8: args.prepare}
	defer func() {
		value := recover()
		result1 = __ractx.t9
		result2 = __ractx.t10
		_ra36d3902RecoverReturn(value)
	}()
	defer func() {
		_ra36d3902RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra36d3902Ctx struct {
	v0     *Store
	v1     string
	v2     string
	v3     string
	v4     string
	v5     string
	v6     int64
	v7     *sessionMeta
	v8     func(context.Context, *sql.Tx) error
	t9     *Session
	t10    error
	v11    context.Context
	v12    *sql.Tx
	v13    error
	v14    bool
	v15    error
	v16    sessionMeta
	v17    *Session
	v18    error
	v19    error
	v20    error
	defers []func()
}

func (__ractx *_ra36d3902Ctx) _ra36d3902Step1() {
	__ractx.v11 = context.Background()
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Step2() {
	__ractx.v12, __ractx.v13 = __ractx.v0.db.BeginTx(__ractx.v11, nil)
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Cond4() bool {
	return __ractx.v13 != nil
}
