package kernel

import "fmt"

func _rac75f6485RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac75f6485RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac75f6485RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac75f6485Loop)
	if !_rac75f6485LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac75f6485LoopMatches(signal _rac75f6485Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac75f6485All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac75f6485Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func checkBase(path string, prior []byte, exists bool, base string) (result1 error) {
	__ractx := &_ra145720ecCtx{v0: path, v1: prior, v2: exists, v3: base}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_ra145720ecRecoverReturn(value)
	}()
	defer func() {
		_ra145720ecRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra145720ecCtx struct {
	v0     string
	v1     []byte
	v2     bool
	v3     string
	t4     error
	defers []func()
}

func (__ractx *_ra145720ecCtx) _ra145720ecCond2() bool {
	return __ractx.v3 == ""
}
func (__ractx *_ra145720ecCtx) _ra145720ecCond5() bool {
	return __ractx.v2
}
func (__ractx *_ra145720ecCtx) _ra145720ecThen6() {
	{
		__ractx.t4 = fmt.Errorf("%w: %s already exists", ErrConflict, __ractx.v0)
		panic(_ra145720ecReturn)
	}
}
func (__ractx *_ra145720ecCtx) _ra145720ecIf4() {
	if __ractx._ra145720ecCond5() {
		__ractx._ra145720ecThen6()
	}
}
func (__ractx *_ra145720ecCtx) _ra145720ecThen3() {
	__ractx._ra145720ecIf4()
	{
		__ractx.t4 = nil
		panic(_ra145720ecReturn)
	}
}
func (__ractx *_ra145720ecCtx) _ra145720ecIf1() {
	if __ractx._ra145720ecCond2() {
		__ractx._ra145720ecThen3()
	}
}
func (__ractx *_ra145720ecCtx) _ra145720ecCond8() bool {
	return !__ractx.v2
}
func (__ractx *_ra145720ecCtx) _ra145720ecThen9() {
	{
		__ractx.t4 = fmt.Errorf("%w: %s is gone", ErrConflict, __ractx.v0)
		panic(_ra145720ecReturn)
	}
}
