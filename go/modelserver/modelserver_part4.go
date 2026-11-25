package modelserver

import "os"

type _ra6e65c2e8Loop struct {
	id        int
	breakLoop bool
}

func _ra6e65c2e8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6e65c2e8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6e65c2e8Return {
		panic(value)
	}
}
func _ra6e65c2e8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6e65c2e8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6e65c2e8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6e65c2e8Loop)
	if !_ra6e65c2e8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6e65c2e8LoopMatches(signal _ra6e65c2e8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6e65c2e8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6e65c2e8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (l *ledger) tail(limit int) (result1 []UsageLine, result2 error) {
	__ractx := &_ra8a4ccd8eCtx{v0: l, v1: limit}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra8a4ccd8eRecoverReturn(value)
	}()
	defer func() {
		_ra8a4ccd8eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8a4ccd8eCtx struct {
	v0     *ledger
	v1     int
	t2     []UsageLine
	t3     error
	v4     []byte
	v5     error
	v6     []UsageLine
	defers []func()
}

func (__ractx *_ra8a4ccd8eCtx) _ra8a4ccd8eStep1() {
	__ractx.v4, __ractx.v5 = os.ReadFile(__ractx.v0.path)
}
func (__ractx *_ra8a4ccd8eCtx) _ra8a4ccd8eCond3() bool {
	return os.IsNotExist(__ractx.v5)
}
func (__ractx *_ra8a4ccd8eCtx) _ra8a4ccd8eThen4() {
	{
		__ractx.t2, __ractx.t3 = nil, nil
		panic(_ra8a4ccd8eReturn)
	}
}
func (__ractx *_ra8a4ccd8eCtx) _ra8a4ccd8eIf2() {
	if __ractx._ra8a4ccd8eCond3() {
		__ractx._ra8a4ccd8eThen4()
	}
}
