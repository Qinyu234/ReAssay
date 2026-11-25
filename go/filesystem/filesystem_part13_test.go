package filesystem

import (
	"reassay/world"
	"testing"
)

func _rac21e4f84RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac21e4f84RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac21e4f84RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac21e4f84Loop)
	if !_rac21e4f84LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac21e4f84LoopMatches(signal _rac21e4f84Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac21e4f84All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac21e4f84Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCdMakesPathsRelativeAndUndoUsesRoot(t *testing.T) {
	__ractx := &_ra72046939Ctx{v0: t}
	defer func() {
		value := recover()
		_ra72046939RecoverReturn(value)
	}()
	defer func() {
		_ra72046939RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra72046939Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     Reply
	v5     string
	v6     error
	v7     string
	v8     string
	v9     error
	v10    bool
	defers []func()
}

func (__ractx *_ra72046939Ctx) _ra72046939Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, nil)
}
func (__ractx *_ra72046939Ctx) _ra72046939Step2() {
	__ractx.v4 = runScript(__ractx.v0, __ractx.v1, "mkdir -p sub && cd sub && echo x > f.txt")
}
func (__ractx *_ra72046939Ctx) _ra72046939Cond4() bool {
	return __ractx.v6 != nil || __ractx.v5 != "x\n"
}
func (__ractx *_ra72046939Ctx) _ra72046939IfInit5() {
	__ractx.v5, __ractx.v6 = __ractx.v2.Read("sub/f.txt")
}
func (__ractx *_ra72046939Ctx) _ra72046939Step7() {
	__ractx.v0.Fatalf("sub/f.txt = %q, %v", __ractx.v5, __ractx.v6)
}
func (__ractx *_ra72046939Ctx) _ra72046939Then6() {
	__ractx._ra72046939Step7()
}
func (__ractx *_ra72046939Ctx) _ra72046939If3() {
	__ractx._ra72046939IfInit5()
	if __ractx._ra72046939Cond4() {
		__ractx._ra72046939Then6()
	}
}
func (__ractx *_ra72046939Ctx) _ra72046939Cond9() bool {
	return __ractx.v4.Cwd != "/alice/proj/sub"
}
func (__ractx *_ra72046939Ctx) _ra72046939Step11() {
	__ractx.v0.Fatalf("cwd = %q, want /alice/proj/sub", __ractx.v4.Cwd)
}
