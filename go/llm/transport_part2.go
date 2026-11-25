package llm

func (__ractx *_ra897110e1Ctx) execute() {
	__ractx._ra897110e1Step1()
	__ractx._ra897110e1If2()
	{
		deferFn := __ractx.v5.Body.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra897110e1Step5()
	__ractx._ra897110e1If6()
	__ractx._ra897110e1If9()
	{
		__ractx.t3, __ractx.t4 = __ractx.v7, nil
		panic(_ra897110e1Return)
	}
}

var _ra897110e1Return = &struct{}{}

type _ra897110e1Loop struct {
	id        int
	breakLoop bool
}

func _ra897110e1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra897110e1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra897110e1Return {
		panic(value)
	}
}
func _ra897110e1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra897110e1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra897110e1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra897110e1Loop)
	if !_ra897110e1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra897110e1LoopMatches(signal _ra897110e1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra897110e1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra897110e1Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func resolve(provider string) (result1 Vendor, result2 error) {
	__ractx := &_ra4d4eb865Ctx{v0: provider}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra4d4eb865RecoverReturn(value)
	}()
	defer func() {
		_ra4d4eb865RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra4d4eb865Ctx struct {
	v0     string
	t1     Vendor
	t2     error
	v3     Vendor
	v4     bool
	defers []func()
}

func (__ractx *_ra4d4eb865Ctx) _ra4d4eb865Cond2() bool {
	return __ractx.v4
}
