package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func _ra6ff7c9deRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6ff7c9deReturn {
		panic(value)
	}
}
func _ra6ff7c9deRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6ff7c9deRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6ff7c9deRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6ff7c9deLoop)
	if !_ra6ff7c9deLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6ff7c9deLoopMatches(signal _ra6ff7c9deLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6ff7c9deAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6ff7c9deAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestRunAtomRollsBackPartialFailure(t *testing.T) {
	__ractx := &_ra4818249eCtx{v0: t}
	defer func() {
		value := recover()
		_ra4818249eRecoverReturn(value)
	}()
	defer func() {
		_ra4818249eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra4818249eCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     Reply
	v5     string
	v6     error
	v7     []world.Record
	v8     bool
	v9     error
	defers []func()
}

func (__ractx *_ra4818249eCtx) _ra4818249eStep1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, map[string]string{"f.txt": "a\n"})
}
func (__ractx *_ra4818249eCtx) _ra4818249eStep2() {
	__ractx.v4 = __ractx.v1.Run(context.Background(), "sed -i -e 's/a/b/' -e 'bad' f.txt", "call-partial")
}
func (__ractx *_ra4818249eCtx) _ra4818249eCond4() bool {
	return __ractx.v4.Err == nil
}
func (__ractx *_ra4818249eCtx) _ra4818249eStep6() {
	__ractx.v0.Fatalf("the second sed script is invalid but the whole segment reported success: %+v", __ractx.v4)
}
func (__ractx *_ra4818249eCtx) _ra4818249eThen5() {
	__ractx._ra4818249eStep6()
}
func (__ractx *_ra4818249eCtx) _ra4818249eIf3() {
	if __ractx._ra4818249eCond4() {
		__ractx._ra4818249eThen5()
	}
}
func (__ractx *_ra4818249eCtx) _ra4818249eStep7() {
	__ractx.v5, __ractx.v6 = __ractx.v2.Read("f.txt")
}
