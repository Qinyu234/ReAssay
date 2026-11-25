package bash

import "testing"

func _ra10a48f34RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra10a48f34RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra10a48f34Return {
		panic(value)
	}
}
func _ra10a48f34RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra10a48f34RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra10a48f34RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra10a48f34Loop)
	if !_ra10a48f34LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra10a48f34LoopMatches(signal _ra10a48f34Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra10a48f34All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra10a48f34Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func samples() map[string]string {
	return map[string]string{"echo": "echo hi > a.txt",
		"cat": "cat a.txt", "ls": "ls", "grep": "grep x a.txt",
		"head": "head -n 1 a.txt", "tail": "tail -n 1 a.txt",
		"wc": "wc -l a.txt", "find": "find .", "diff": "diff a.txt b.txt",
		"pwd": "pwd", "touch": "touch a.txt", "rm": "rm a.txt",
		"rmdir": "rmdir d", "mkdir": "mkdir d", "cp": "cp a.txt b.txt",
		"mv": "mv a.txt b.txt", "sed": "sed -i s/a/b/ a.txt", "cd": "cd sub"}
}
func TestEveryVerbParses(t *testing.T) {
	__ractx := &_raf17cbb9cCtx{v0: t}
	defer func() {
		value := recover()
		_raf17cbb9cRecoverReturn(value)
	}()
	defer func() {
		_raf17cbb9cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf17cbb9cCtx struct {
	v0     *testing.T
	v1     string
	v2     string
	v3     bool
	v4     error
	defers []func()
	t6     []string
}

func (__ractx *_raf17cbb9cCtx) _raf17cbb9cRangeValue2() {
	__ractx.t6 = Verbs()
}
func (__ractx *_raf17cbb9cCtx) _raf17cbb9cStep4() {
	__ractx.v2, __ractx.v3 = samples()[__ractx.v1]
}
