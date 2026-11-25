package bash

import "testing"

func TestParseScriptSkipsCommentsAndBlanks(t *testing.T) {
	__ractx := &_ra7e6e3c0eCtx{v0: t}
	defer func() {
		value := recover()
		_ra7e6e3c0eRecoverReturn(value)
	}()
	defer func() {
		_ra7e6e3c0eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7e6e3c0eCtx struct {
	v0     *testing.T
	v1     *Script
	v2     error
	defers []func()
}

func (__ractx *_ra7e6e3c0eCtx) _ra7e6e3c0eStep1() {
	__ractx.v1, __ractx.v2 = ParseScript("\n# a comment\necho hi\n\n")
}
func (__ractx *_ra7e6e3c0eCtx) _ra7e6e3c0eCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra7e6e3c0eCtx) _ra7e6e3c0eStep5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra7e6e3c0eCtx) _ra7e6e3c0eThen4() {
	__ractx._ra7e6e3c0eStep5()
}
func (__ractx *_ra7e6e3c0eCtx) _ra7e6e3c0eIf2() {
	if __ractx._ra7e6e3c0eCond3() {
		__ractx._ra7e6e3c0eThen4()
	}
}
func (__ractx *_ra7e6e3c0eCtx) _ra7e6e3c0eCond7() bool {
	return len(__ractx.v1.Atoms) != 1 || __ractx.v1.Atoms[0].Line != "echo hi"
}
func (__ractx *_ra7e6e3c0eCtx) _ra7e6e3c0eStep9() {
	__ractx.v0.Fatalf("atoms = %v", __ractx.v1.Atoms)
}
func (__ractx *_ra7e6e3c0eCtx) _ra7e6e3c0eThen8() {
	__ractx._ra7e6e3c0eStep9()
}
func (__ractx *_ra7e6e3c0eCtx) _ra7e6e3c0eIf6() {
	if __ractx._ra7e6e3c0eCond7() {
		__ractx._ra7e6e3c0eThen8()
	}
}
func (__ractx *_ra7e6e3c0eCtx) execute() {
	__ractx._ra7e6e3c0eStep1()
	__ractx._ra7e6e3c0eIf2()
	__ractx._ra7e6e3c0eIf6()
}

var _ra7e6e3c0eReturn = &struct{}{}

type _ra7e6e3c0eLoop struct {
	id        int
	breakLoop bool
}

func _ra7e6e3c0eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7e6e3c0eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7e6e3c0eReturn {
		panic(value)
	}
}
func _ra7e6e3c0eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7e6e3c0eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7e6e3c0eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7e6e3c0eLoop)
	if !_ra7e6e3c0eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
