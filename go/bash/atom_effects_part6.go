package bash

func _raee7fd936RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raee7fd936Loop)
	if !_raee7fd936LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raee7fd936LoopMatches(signal _raee7fd936Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raee7fd936All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raee7fd936Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func effectReadOnly(program string, argv []string) (result1 bool) {
	__ractx := &_ra964b7a8cCtx{v0: program, v1: argv}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra964b7a8cRecoverReturn(value)
	}()
	defer func() {
		_ra964b7a8cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra964b7a8cCtx struct {
	v0     string
	v1     []string
	t2     bool
	v3     string
	v4     bool
	v5     map[string]bool
	v6     string
	defers []func()
}

func (__ractx *_ra964b7a8cCtx) _ra964b7a8cStep1() {
	__ractx.v3, __ractx.v4 = effectKind(__ractx.v0)
}
func (__ractx *_ra964b7a8cCtx) _ra964b7a8cCond3() bool {
	return !__ractx.v4
}
func (__ractx *_ra964b7a8cCtx) _ra964b7a8cThen4() {
	{
		__ractx.t2 = false
		panic(_ra964b7a8cReturn)
	}
}
func (__ractx *_ra964b7a8cCtx) _ra964b7a8cIf2() {
	if __ractx._ra964b7a8cCond3() {
		__ractx._ra964b7a8cThen4()
	}
}
func (__ractx *_ra964b7a8cCtx) _ra964b7a8cStep5() {
	__ractx.v5 = effectReadOnlyVerbs[__ractx.v3]
}
func (__ractx *_ra964b7a8cCtx) _ra964b7a8cCond7() bool {
	return len(__ractx.v5) == 0
}
func (__ractx *_ra964b7a8cCtx) _ra964b7a8cThen8() {
	{
		__ractx.t2 = false
		panic(_ra964b7a8cReturn)
	}
}
func (__ractx *_ra964b7a8cCtx) _ra964b7a8cIf6() {
	if __ractx._ra964b7a8cCond7() {
		__ractx._ra964b7a8cThen8()
	}
}
func (__ractx *_ra964b7a8cCtx) _ra964b7a8cStep9() {
	__ractx.v6 = effectSubcommand(__ractx.v1)
}
