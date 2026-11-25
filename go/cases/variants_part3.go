package cases

import "fmt"

func (__ractx *_rafaae914Ctx) execute() {
	__ractx._rafaae914Range1()
	{
		__ractx.t1 = nil
		panic(_rafaae914Return)
	}
}

var _rafaae914Return = &struct{}{}

type _rafaae914Loop struct {
	id        int
	breakLoop bool
}

func _rafaae914RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafaae914RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafaae914Return {
		panic(value)
	}
}
func _rafaae914RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafaae914RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafaae914RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafaae914Loop)
	if !_rafaae914LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafaae914LoopMatches(signal _rafaae914Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafaae914All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafaae914Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (p Plan) validateCommand(command Command, seen map[string]bool) (result1 error) {
	__ractx := &_ra9bea1a3eCtx{v0: p, v1: command, v2: seen}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra9bea1a3eRecoverReturn(value)
	}()
	defer func() {
		_ra9bea1a3eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra9bea1a3eCtx struct {
	v0     Plan
	v1     Command
	v2     map[string]bool
	t3     error
	v4     error
	v5     string
	defers []func()
	t7     map[string]string
}

func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eCond2() bool {
	return !slugRE.MatchString(__ractx.v1.Name)
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eThen3() {
	{
		__ractx.t3 = fmt.Errorf("%s: invalid command name %q", __ractx.v0.ID, __ractx.v1.Name)
		panic(_ra9bea1a3eReturn)
	}
}
