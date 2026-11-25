package cases

func _ra2bda2a53RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2bda2a53Return {
		panic(value)
	}
}
func _ra2bda2a53RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2bda2a53RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2bda2a53RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2bda2a53Loop)
	if !_ra2bda2a53LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2bda2a53LoopMatches(signal _ra2bda2a53Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2bda2a53All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2bda2a53Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func usesRace(variant Variant) (result1 bool) {
	__ractx := &_rae0147404Ctx{v0: variant}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rae0147404RecoverReturn(value)
	}()
	defer func() {
		_rae0147404RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rae0147404Ctx struct {
	v0     Variant
	t1     bool
	v2     Command
	v3     string
	defers []func()
	t5     []Command
	t6     []string
}

func (__ractx *_rae0147404Ctx) _rae0147404RangeValue2() {
	__ractx.t5 = __ractx.v0.Commands
}
func (__ractx *_rae0147404Ctx) _rae0147404RangeValue5() {
	__ractx.t6 = __ractx.v2.Argv
}
func (__ractx *_rae0147404Ctx) _rae0147404Cond8() bool {
	return __ractx.v3 == "-race"
}
func (__ractx *_rae0147404Ctx) _rae0147404Then9() {
	{
		__ractx.t1 = true
		panic(_rae0147404Return)
	}
}
func (__ractx *_rae0147404Ctx) _rae0147404If7() {
	if __ractx._rae0147404Cond8() {
		__ractx._rae0147404Then9()
	}
}
func (__ractx *_rae0147404Ctx) _rae0147404Loop6() {
	__ractx._rae0147404If7()
}
