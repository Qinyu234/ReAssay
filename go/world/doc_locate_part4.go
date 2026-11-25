package world

func _racb3d45d8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_racb3d45d8Loop)
	if !_racb3d45d8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _racb3d45d8LoopMatches(signal _racb3d45d8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _racb3d45d8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _racb3d45d8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func pickUnique(starts []int, hint uint64, missing error) (result1 int, result2 error) {
	__ractx := &_rad8a9f535Ctx{v0: starts, v1: hint, v2: missing}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_rad8a9f535RecoverReturn(value)
	}()
	defer func() {
		_rad8a9f535RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rad8a9f535Ctx struct {
	v0     []int
	v1     uint64
	v2     error
	t3     int
	t4     error
	defers []func()
	t6     int
}

func (__ractx *_rad8a9f535Ctx) _rad8a9f535Case2() bool {
	return __ractx.t6 == 0
}
func (__ractx *_rad8a9f535Ctx) _rad8a9f535CaseBody3() {
	{
		__ractx.t3, __ractx.t4 = 0, __ractx.v2
		panic(_rad8a9f535Return)
	}
}
func (__ractx *_rad8a9f535Ctx) _rad8a9f535Case4() bool {
	return __ractx.t6 == 1
}
func (__ractx *_rad8a9f535Ctx) _rad8a9f535CaseBody5() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v0[0], nil
		panic(_rad8a9f535Return)
	}
}
func (__ractx *_rad8a9f535Ctx) _rad8a9f535Cond8() bool {
	return __ractx.v1 >= 1 && containsInt(__ractx.v0, int(__ractx.v1-1))
}
func (__ractx *_rad8a9f535Ctx) _rad8a9f535Then9() {
	{
		__ractx.t3, __ractx.t4 = int(__ractx.v1-1), nil
		panic(_rad8a9f535Return)
	}
}
func (__ractx *_rad8a9f535Ctx) _rad8a9f535If7() {
	if __ractx._rad8a9f535Cond8() {
		__ractx._rad8a9f535Then9()
	}
}
func (__ractx *_rad8a9f535Ctx) _rad8a9f535SwitchDefault6() {
	__ractx._rad8a9f535If7()
	{
		__ractx.t3, __ractx.t4 = 0, errAmbiguous
		panic(_rad8a9f535Return)
	}
}
