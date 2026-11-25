package bash

func (__ractx *_rac4e8dc35Ctx) execute() {
	__ractx._rac4e8dc35Step1()
	__ractx._rac4e8dc35If2()
	__ractx._rac4e8dc35Step6()
	{
		__ractx.v6 = *new(string)
	}
	__ractx._rac4e8dc35Step7()
	__ractx._rac4e8dc35For8()
	__ractx._rac4e8dc35If35()
	{
		__ractx.t2, __ractx.t3 = &step{kind: stepHead, path: __ractx.v6, lines: __ractx.v5, tail: __ractx.v1}, nil
		panic(_rac4e8dc35Return)
	}
}

var _rac4e8dc35Return = &struct{}{}

type _rac4e8dc35Loop struct {
	id        int
	breakLoop bool
}

func _rac4e8dc35RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac4e8dc35RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac4e8dc35Return {
		panic(value)
	}
}
func _rac4e8dc35RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac4e8dc35RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac4e8dc35RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac4e8dc35Loop)
	if !_rac4e8dc35LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac4e8dc35LoopMatches(signal _rac4e8dc35Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac4e8dc35All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac4e8dc35Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseWc(args []string) (result1 *step, result2 error) {
	__ractx := &_rafce3452eCtx{v0: args}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_rafce3452eRecoverReturn(value)
	}()
	defer func() {
		_rafce3452eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rafce3452eCtx struct {
	v0     []string
	t1     *step
	t2     error
	v3     wcMode
	v4     string
	v5     bool
	v6     string
	defers []func()
	t8     []string
	t9     string
}
