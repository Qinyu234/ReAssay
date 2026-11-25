package filesystem

import (
	"reassay/world"
	"testing"
)

func _ra7fc019e6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7fc019e6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7fc019e6Return {
		panic(value)
	}
}
func _ra7fc019e6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7fc019e6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7fc019e6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7fc019e6Loop)
	if !_ra7fc019e6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7fc019e6LoopMatches(signal _ra7fc019e6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7fc019e6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7fc019e6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestNestedSubshellAndBrace(t *testing.T) {
	__ractx := &_ra85ee1307Ctx{v0: t}
	defer func() {
		value := recover()
		_ra85ee1307RecoverReturn(value)
	}()
	defer func() {
		_ra85ee1307RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra85ee1307Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     Reply
	v4     string
	v5     error
	v6     []string
	v7     string
	defers []func()
}

func (__ractx *_ra85ee1307Ctx) _ra85ee1307Step1() {
	__ractx.v1, __ractx.v2, _ = newManager(__ractx.v0, nil)
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Step2() {
	__ractx.v3 = runScript(__ractx.v0, __ractx.v1,
		"mkdir -p a/b && ( cd a && { cd b; echo deep > z.txt; } && pwd ) && pwd")
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Cond4() bool {
	return __ractx.v3.Cwd != "/alice/proj"
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Step6() {
	__ractx.v0.Fatalf("cwd = %q, want /alice/proj", __ractx.v3.Cwd)
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307Then5() {
	__ractx._ra85ee1307Step6()
}
func (__ractx *_ra85ee1307Ctx) _ra85ee1307If3() {
	if __ractx._ra85ee1307Cond4() {
		__ractx._ra85ee1307Then5()
	}
}
