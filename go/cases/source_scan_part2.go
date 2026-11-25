package cases

import (
	"fmt"
	"go/parser"
	"go/token"
)

func (__ractx *_ra2485ecbbCtx) _ra2485ecbbLoop7() {
	__ractx._ra2485ecbbIf8()
}
func (__ractx *_ra2485ecbbCtx) _ra2485ecbbRange5() {
	__ractx._ra2485ecbbRangeValue6()
	for _, __ractx.v4 = range __ractx.t7 {
		if _ra2485ecbbRunLoop(1, func() {
			__ractx._ra2485ecbbLoop7()
		}) {
			return
		}
	}
}
func (__ractx *_ra2485ecbbCtx) execute() {
	{
		__ractx.v2 = *new([]string)
	}
	__ractx._ra2485ecbbStep1()
	__ractx._ra2485ecbbIf2()
	__ractx._ra2485ecbbRange5()
	{
		__ractx.t1 = nil
		panic(_ra2485ecbbReturn)
	}
}

var _ra2485ecbbReturn = &struct{}{}

type _ra2485ecbbLoop struct {
	id        int
	breakLoop bool
}

func _ra2485ecbbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2485ecbbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2485ecbbReturn {
		panic(value)
	}
}
func _ra2485ecbbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2485ecbbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2485ecbbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2485ecbbLoop)
	if !_ra2485ecbbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2485ecbbLoopMatches(signal _ra2485ecbbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2485ecbbAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2485ecbbAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func checkGoComments(path string) error {
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if len(file.Comments) != 0 {
		return fmt.Errorf("%s: Go comments are not allowed", path)
	}
	return nil
}
