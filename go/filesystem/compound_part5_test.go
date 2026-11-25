package filesystem

import (
	"reassay/world"
	"testing"
)

var _raec3de35dReturn = &struct{}{}

type _raec3de35dLoop struct {
	id        int
	breakLoop bool
}

func _raec3de35dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raec3de35dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raec3de35dReturn {
		panic(value)
	}
}
func _raec3de35dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raec3de35dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raec3de35dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raec3de35dLoop)
	if !_raec3de35dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raec3de35dLoopMatches(signal _raec3de35dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raec3de35dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raec3de35dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestSubshellDoesNotLeakCwd(t *testing.T) {
	__ractx := &_ra6d8c1ae1Ctx{v0: t}
	defer func() {
		value := recover()
		_ra6d8c1ae1RecoverReturn(value)
	}()
	defer func() {
		_ra6d8c1ae1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra6d8c1ae1Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     Reply
	v4     string
	v5     error
	defers []func()
}

func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Step1() {
	__ractx.v1, __ractx.v2, _ = newManager(__ractx.v0, map[string]string{"sub/x.txt": "hi\n"})
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Step2() {
	__ractx.v3 = runScript(__ractx.v0, __ractx.v1, "mkdir -p sub && echo hi > sub/x.txt && ( cd sub && cat x.txt ) && pwd")
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Cond4() bool {
	return __ractx.v3.Cwd != "/alice/proj"
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Step6() {
	__ractx.v0.Fatalf("cwd leaked out of the subshell: %q", __ractx.v3.Cwd)
}
func (__ractx *_ra6d8c1ae1Ctx) _ra6d8c1ae1Then5() {
	__ractx._ra6d8c1ae1Step6()
}
