package filesystem

import "testing"

func _raf5dca181RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf5dca181Return {
		panic(value)
	}
}
func _raf5dca181RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf5dca181RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf5dca181RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf5dca181Loop)
	if !_raf5dca181LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf5dca181LoopMatches(signal _raf5dca181Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf5dca181All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf5dca181Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestFindAndDiff(t *testing.T) {
	manager, _, _ := newManager(t, map[string]string{"a.txt": "x\n", "d/b.txt": "y\n", "d/c.go": "z\n"})
	if got := runScript(t, manager, "find d -name *.txt").Output; got != "d/b.txt\n" {
		t.Fatalf("find = %q", got)
	}
	if got := runScript(t, manager, "diff a.txt d/b.txt").Output; got != "1\t<x\t>y\n" {
		t.Fatalf("diff = %q", got)
	}
}
func TestPipes(t *testing.T) {
	__ractx := &_raadf2bf33Ctx{v0: t}
	defer func() {
		value := recover()
		_raadf2bf33RecoverReturn(value)
	}()
	defer func() {
		_raadf2bf33RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raadf2bf33Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     string
	v3     string
	v4     string
	defers []func()
}

func (__ractx *_raadf2bf33Ctx) _raadf2bf33Step1() {
	__ractx.v1, _, _ = newManager(__ractx.v0, map[string]string{"a.txt": "b\na\nc\na\n"})
}
func (__ractx *_raadf2bf33Ctx) _raadf2bf33Cond3() bool {
	return __ractx.v2 != "a\na\nb\nc\n"
}
func (__ractx *_raadf2bf33Ctx) _raadf2bf33IfInit4() {
	__ractx.v2 = runScript(__ractx.v0, __ractx.v1, "cat a.txt | sort").Output
}
func (__ractx *_raadf2bf33Ctx) _raadf2bf33Step6() {
	__ractx.v0.Fatalf("sort = %q", __ractx.v2)
}
func (__ractx *_raadf2bf33Ctx) _raadf2bf33Then5() {
	__ractx._raadf2bf33Step6()
}
