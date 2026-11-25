package world

func (__ractx *_ra2357a107Ctx) _ra2357a107If13() {
	if __ractx._ra2357a107Cond14() {
		__ractx._ra2357a107Then15()
	}
}
func (__ractx *_ra2357a107Ctx) execute() {
	__ractx._ra2357a107Step1()
	__ractx._ra2357a107If2()
	__ractx._ra2357a107Step5()
	__ractx._ra2357a107If6()
	__ractx._ra2357a107Step9()
	__ractx._ra2357a107If10()
	__ractx._ra2357a107If13()
	{
		__ractx.t5, __ractx.t6 = __ractx.v0.Splice(uint64(__ractx.v7)+1,
			uint64(__ractx.v7)+uint64(len(__ractx.v10)), __ractx.v9)
		panic(_ra2357a107Return)
	}
}

var _ra2357a107Return = &struct{}{}

type _ra2357a107Loop struct {
	id        int
	breakLoop bool
}

func _ra2357a107RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2357a107RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2357a107Return {
		panic(value)
	}
}
func _ra2357a107RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2357a107RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2357a107RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2357a107Loop)
	if !_ra2357a107LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2357a107LoopMatches(signal _ra2357a107Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2357a107All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2357a107Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func RestoreBytes(prior, pre, post, anchor []byte, hint uint64) ([]byte, error) {
	doc, err := ParseDoc(prior)
	if err != nil {
		return nil, err
	}
	next, err := restoreBlock(doc, pre, post, anchor, hint)
	if err != nil {
		return nil, err
	}
	return next.Render(), nil
}
func equalLines(a, b []string) (result1 bool) {
	__ractx := &_ra591b233Ctx{v0: a, v1: b}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra591b233RecoverReturn(value)
	}()
	defer func() {
		_ra591b233RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
