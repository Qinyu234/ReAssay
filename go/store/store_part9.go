package store

import (
	"fmt"
	"path/filepath"
	"strings"
)

func _ra34bd90aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Store) Close() error {
	return s.db.Close()
}
func databasePath(url string) (result1 string, result2 error) {
	__ractx := &_raae3466cCtx{v0: url}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_raae3466cRecoverReturn(value)
	}()
	defer func() {
		_raae3466cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raae3466cCtx struct {
	v0     string
	t1     string
	t2     error
	v3     string
	defers []func()
}

func (__ractx *_raae3466cCtx) _raae3466cCond2() bool {
	return __ractx.v0 == ""
}
func (__ractx *_raae3466cCtx) _raae3466cThen3() {
	{
		__ractx.t1, __ractx.t2 = filepath.Join(Home(), "reassay.db"), nil
		panic(_raae3466cReturn)
	}
}
func (__ractx *_raae3466cCtx) _raae3466cIf1() {
	if __ractx._raae3466cCond2() {
		__ractx._raae3466cThen3()
	}
}
func (__ractx *_raae3466cCtx) _raae3466cStep4() {
	__ractx.v3 = strings.ToLower(__ractx.v0)
}
func (__ractx *_raae3466cCtx) _raae3466cCond6() bool {
	return strings.HasPrefix(__ractx.v3, "sqlite:") || strings.Contains(__ractx.v0, "://")
}
func (__ractx *_raae3466cCtx) _raae3466cThen7() {
	{
		__ractx.t1, __ractx.t2 = "", fmt.Errorf("unrecognized database URL: %s (only file paths are accepted)", __ractx.v0)
		panic(_raae3466cReturn)
	}
}
func (__ractx *_raae3466cCtx) _raae3466cIf5() {
	if __ractx._raae3466cCond6() {
		__ractx._raae3466cThen7()
	}
}
func (__ractx *_raae3466cCtx) execute() {
	__ractx._raae3466cIf1()
	__ractx._raae3466cStep4()
	__ractx._raae3466cIf5()
	{
		__ractx.t1, __ractx.t2 = __ractx.v0, nil
		panic(_raae3466cReturn)
	}
}

var _raae3466cReturn = &struct{}{}

type _raae3466cLoop struct {
	id        int
	breakLoop bool
}

func _raae3466cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raae3466cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raae3466cReturn {
		panic(value)
	}
}
