package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

type _ra36d3902Loop struct {
	id        int
	breakLoop bool
}

func _ra36d3902RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra36d3902RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra36d3902Return {
		panic(value)
	}
}
func _ra36d3902RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra36d3902RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra36d3902RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra36d3902Loop)
	if !_ra36d3902LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra36d3902LoopMatches(signal _ra36d3902Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra36d3902All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra36d3902Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func validateSession(provider, model string) error {
	if strings.TrimSpace(provider) == "" {
		return errors.New("provider must not be empty")
	}
	if strings.TrimSpace(model) == "" {
		return errors.New("model must not be empty")
	}
	return nil
}
func (s *Store) CreateChild(cwd, provider, model, parent string, depth int) (result1 *Session, result2 error) {
	__ractx := &_ra8c309d2aCtx{v0: s, v1: cwd, v2: provider, v3: model, v4: parent, v5: depth}
	defer func() {
		value := recover()
		result1 = __ractx.t6
		result2 = __ractx.t7
		_ra8c309d2aRecoverReturn(value)
	}()
	defer func() {
		_ra8c309d2aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8c309d2aCtx struct {
	v0     *Store
	v1     string
	v2     string
	v3     string
	v4     string
	v5     int
	t6     *Session
	t7     error
	v8     error
	v9     sessionMeta
	v10    func(ctx context.Context, tx *sql.Tx) error
	defers []func()
}

func (__ractx *_ra8c309d2aCtx) _ra8c309d2aCond2() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra8c309d2aCtx) _ra8c309d2aIfInit3() {
	__ractx.v8 = validateSession(__ractx.v2, __ractx.v3)
}
