package configuration

func (__ractx *_raff476246Ctx) _raff476246Loop3() {
	__ractx._raff476246Step4()
	__ractx._raff476246Switch5()
	__ractx._raff476246If10()
	__ractx._raff476246If13()
}
func (__ractx *_raff476246Ctx) _raff476246Range1() {
	__ractx._raff476246RangeValue2()
	for __ractx.v2, __ractx.v3 = range __ractx.t6 {
		if _raff476246RunLoop(1, func() {
			__ractx._raff476246Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_raff476246Ctx) execute() {
	__ractx._raff476246Range1()
	{
		__ractx.t1 = nil
		panic(_raff476246Return)
	}
}

var _raff476246Return = &struct{}{}

type _raff476246Loop struct {
	id        int
	breakLoop bool
}

func _raff476246RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raff476246RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raff476246Return {
		panic(value)
	}
}
func _raff476246RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raff476246RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raff476246RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raff476246Loop)
	if !_raff476246LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raff476246LoopMatches(signal _raff476246Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raff476246All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raff476246Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
