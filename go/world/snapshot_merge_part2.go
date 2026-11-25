package world

func (__ractx *_ra1c41b764Ctx) execute() {
	__ractx._ra1c41b764Step1()
	__ractx._ra1c41b764If2()
	__ractx._ra1c41b764If6()
	__ractx._ra1c41b764If10()
	{
		__ractx.t3, __ractx.t4 = __ractx.v6, nil
		panic(_ra1c41b764Return)
	}
}

var _ra1c41b764Return = &struct{}{}

type _ra1c41b764Loop struct {
	id        int
	breakLoop bool
}

func _ra1c41b764RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1c41b764RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1c41b764Return {
		panic(value)
	}
}
func _ra1c41b764RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1c41b764RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1c41b764RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1c41b764Loop)
	if !_ra1c41b764LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1c41b764LoopMatches(signal _ra1c41b764Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1c41b764All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1c41b764Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func mergeRenames(before, after *Snapshot, diff Diff,
	pairs *[]Pair) (result1 map[string]bool, result2 map[string]bool) {
	__ractx := &_raa39a6129Ctx{v0: before, v1: after, v2: diff, v3: pairs}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		_raa39a6129RecoverReturn(value)
	}()
	defer func() {
		_raa39a6129RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa39a6129Ctx struct {
	v0     *Snapshot
	v1     *Snapshot
	v2     Diff
	v3     *[]Pair
	t4     map[string]bool
	t5     map[string]bool
	v6     map[string]bool
	v7     map[string]bool
	v8     string
	v9     string
	defers []func()
	t11    []string
	t12    []string
}

func (__ractx *_raa39a6129Ctx) _raa39a6129Step1() {
	__ractx.v6 = make(map[string]bool, len(__ractx.v2.Removed))
	__ractx.v7 = make(map[string]bool, len(__ractx.v2.Added))
}
