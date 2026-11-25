package bash

func (__ractx *_racf3d3bbdCtx) _racf3d3bbdIf35() {
	if __ractx._racf3d3bbdCond36() {
		__ractx._racf3d3bbdThen37()
	}
}
func (__ractx *_racf3d3bbdCtx) execute() {
	{
		__ractx.v3 = *new(grepOpts)
	}
	__ractx._racf3d3bbdStep1()
	__ractx._racf3d3bbdFor2()
	__ractx._racf3d3bbdStep30()
	__ractx._racf3d3bbdIf31()
	__ractx._racf3d3bbdStep34()
	__ractx._racf3d3bbdIf35()
	{
		__ractx.t1, __ractx.t2 = __ractx.v8, nil
		panic(_racf3d3bbdReturn)
	}
}

var _racf3d3bbdReturn = &struct{}{}

type _racf3d3bbdLoop struct {
	id        int
	breakLoop bool
}

func _racf3d3bbdRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _racf3d3bbdRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _racf3d3bbdReturn {
		panic(value)
	}
}
func _racf3d3bbdRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _racf3d3bbdRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _racf3d3bbdRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_racf3d3bbdLoop)
	if !_racf3d3bbdLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _racf3d3bbdLoopMatches(signal _racf3d3bbdLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _racf3d3bbdAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _racf3d3bbdAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseHeadTail(args []string, tail bool) (result1 *step, result2 error) {
	__ractx := &_rac4e8dc35Ctx{v0: args, v1: tail}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_rac4e8dc35RecoverReturn(value)
	}()
	defer func() {
		_rac4e8dc35RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
