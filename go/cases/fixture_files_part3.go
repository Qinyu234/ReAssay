package cases

import (
	"path/filepath"
	"strings"
)

func _ra8cc4a41dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8cc4a41dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8cc4a41dReturn {
		panic(value)
	}
}
func _ra8cc4a41dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8cc4a41dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8cc4a41dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8cc4a41dLoop)
	if !_ra8cc4a41dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8cc4a41dLoopMatches(signal _ra8cc4a41dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8cc4a41dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8cc4a41dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func isTestCase(name, base string) bool {
	if strings.Contains(base, "test") || strings.Contains(base, "spec") {
		return true
	}
	return hasTestDirectory(name)
}
func hasTestDirectory(name string) bool {
	for _, part := range strings.Split(filepath.ToSlash(name), "/") {
		if isTestSegment(part) {
			return true
		}
	}
	return false
}
func isTestSegment(part string) (result1 bool) {
	__ractx := &_rabd03f902Ctx{v0: part}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rabd03f902RecoverReturn(value)
	}()
	defer func() {
		_rabd03f902RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rabd03f902Ctx struct {
	v0     string
	t1     bool
	defers []func()
}

func (__ractx *_rabd03f902Ctx) execute() {
	{
		__ractx.t1 = _raAny(func() bool {
			return __ractx.v0 == "test"
		}, func() bool {
			return __ractx.v0 == "tests"
		}, func() bool {
			return __ractx.v0 == "spec"
		}, func() bool {
			return __ractx.v0 == "specs"
		})
		panic(_rabd03f902Return)
	}
}

var _rabd03f902Return = &struct{}{}

type _rabd03f902Loop struct {
	id        int
	breakLoop bool
}
