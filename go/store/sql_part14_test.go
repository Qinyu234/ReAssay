package store

import (
	"path/filepath"
	"sync"
	"testing"
)

func _ra4d3697fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4d3697fReturn {
		panic(value)
	}
}
func _ra4d3697fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4d3697fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4d3697fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4d3697fLoop)
	if !_ra4d3697fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4d3697fLoopMatches(signal _ra4d3697fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4d3697fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4d3697fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestConcurrentAppendAcrossConnections(t *testing.T) {
	__ractx := &_ra711bba47Ctx{v0: t}
	defer func() {
		value := recover()
		_ra711bba47RecoverReturn(value)
	}()
	defer func() {
		_ra711bba47RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra711bba47Ctx struct {
	v0  *testing.T
	v1  string
	v2  *Store
	v3  *Session
	v4  error
	v5  *Store
	v6  *Session
	v7  *Session
	v8  sync.WaitGroup
	v9  chan error
	v10 struct {
		session *Session
		content string
	}
	v11    error
	v12    *Session
	v13    map[int64]bool
	v14    Event
	defers []func()
	t16    []struct {
		session *Session
		content string
	}
	t17 chan error
	t18 []Event
}

func (__ractx *_ra711bba47Ctx) _ra711bba47Step1() {
	__ractx.v1 = filepath.Join(__ractx.v0.TempDir(), "test.db")
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step2() {
	__ractx.v2 = openAt(__ractx.v0, __ractx.v1)
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step3() {
	__ractx.v3, __ractx.v4 = __ractx.v2.Resume(`/work/a`, "deepseek", "flash")
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Cond5() bool {
	return __ractx.v4 != nil
}
