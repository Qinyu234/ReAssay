package gate

import "testing"

func _raac6c4906RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raac6c4906Return {
		panic(value)
	}
}
func _raac6c4906RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raac6c4906RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raac6c4906RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raac6c4906Loop)
	if !_raac6c4906LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raac6c4906LoopMatches(signal _raac6c4906Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raac6c4906All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raac6c4906Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}

type depRule struct {
	pkg            string
	denyReassay    bool
	allowedReassay map[string]bool
	forbidden      map[string]bool
	desc           string
}

func Test04DependencyDirections(t *testing.T) {
	__ractx := &_raf8625f78Ctx{v0: t}
	defer func() {
		value := recover()
		_raf8625f78RecoverReturn(value)
	}()
	defer func() {
		_raf8625f78RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf8625f78Ctx struct {
	v0     *testing.T
	v1     string
	v2     []depRule
	v3     depRule
	v4     string
	v5     []string
	v6     []string
	v7     []string
	v8     string
	defers []func()
	t10    []depRule
	t11    []string
}

func (__ractx *_raf8625f78Ctx) _raf8625f78Step1() {
	__ractx.v1 = repoRoot(__ractx.v0)
}
