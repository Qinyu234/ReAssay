package bash

func (__ractx *_ra7af50873Ctx) execute() {
	__ractx._ra7af50873Step1()
	__ractx._ra7af50873If2()
	__ractx._ra7af50873Step5()
	__ractx._ra7af50873Switch6()
	{
		__ractx.t2, __ractx.t3 = &step{kind: __ractx.v6, path: __ractx.v4}, nil
		panic(_ra7af50873Return)
	}
}

var _ra7af50873Return = &struct{}{}

type _ra7af50873Loop struct {
	id        int
	breakLoop bool
}

func _ra7af50873RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7af50873RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7af50873Return {
		panic(value)
	}
}
func _ra7af50873RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7af50873RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7af50873RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7af50873Loop)
	if !_ra7af50873LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7af50873LoopMatches(signal _ra7af50873Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7af50873All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7af50873Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseCd(args []string) (*step, error) {
	if len(args) == 0 {
		return &step{kind: stepCd}, nil
	}
	path, err := oneArg(args, "cd takes at most one directory")
	if err != nil {
		return nil, err
	}
	return &step{kind: stepCd, path: path}, nil
}
func parseMkdir(args []string) (result1 *step, result2 error) {
	__ractx := &_ra23763f82Ctx{v0: args}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra23763f82RecoverReturn(value)
	}()
	defer func() {
		_ra23763f82RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra23763f82Ctx struct {
	v0     []string
	t1     *step
	t2     error
	v3     bool
	v4     string
	v5     error
	defers []func()
}
