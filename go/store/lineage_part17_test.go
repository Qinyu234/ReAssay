package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func _raa737b316RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa737b316RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa737b316Return {
		panic(value)
	}
}
func _raa737b316RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa737b316RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa737b316RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa737b316Loop)
	if !_raa737b316LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa737b316LoopMatches(signal _raa737b316Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa737b316All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa737b316Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestLegacyDatabaseWithoutSessionMeta(t *testing.T) {
	__ractx := &_racff9f2f7Ctx{v0: t}
	defer func() {
		value := recover()
		_racff9f2f7RecoverReturn(value)
	}()
	defer func() {
		_racff9f2f7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _racff9f2f7Ctx struct {
	v0     *testing.T
	v1     string
	v2     *sql.DB
	v3     error
	v4     []string
	v5     string
	v6     error
	v7     error
	v8     *Store
	v9     *Session
	v10    *Session
	v11    string
	v12    string
	v13    int
	v14    string
	v15    []*Session
	v16    []*Session
	defers []func()
	t18    []string
}

func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step1() {
	__ractx.v1 = filepath.Join(__ractx.v0.TempDir(), "legacy.db")
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step2() {
	__ractx.v2, __ractx.v3 = sql.Open(sqliteDriver, sqliteDSN(__ractx.v1))
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
