package world

func _rac3861f8fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac3861f8fLoop)
	if !_rac3861f8fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac3861f8fLoopMatches(signal _rac3861f8fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac3861f8fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac3861f8fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (w *World) PriorBytes(snapshot *Snapshot, path string) (result1 []byte, result2 bool, result3 error) {
	__ractx := &_ra83daf2eaCtx{v0: w, v1: snapshot, v2: path}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		result3 = __ractx.t5
		_ra83daf2eaRecoverReturn(value)
	}()
	defer func() {
		_ra83daf2eaRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra83daf2eaCtx struct {
	v0     *World
	v1     *Snapshot
	v2     string
	t3     []byte
	t4     bool
	t5     error
	v6     string
	v7     bool
	v8     []byte
	v9     bool
	v10    error
	defers []func()
}

func (__ractx *_ra83daf2eaCtx) _ra83daf2eaStep1() {
	__ractx.v6, __ractx.v7 = __ractx.v1.Files[__ractx.v2]
}
func (__ractx *_ra83daf2eaCtx) _ra83daf2eaCond3() bool {
	return !__ractx.v7
}
func (__ractx *_ra83daf2eaCtx) _ra83daf2eaThen4() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = nil, false, nil
		panic(_ra83daf2eaReturn)
	}
}
func (__ractx *_ra83daf2eaCtx) _ra83daf2eaIf2() {
	if __ractx._ra83daf2eaCond3() {
		__ractx._ra83daf2eaThen4()
	}
}
func (__ractx *_ra83daf2eaCtx) _ra83daf2eaStep5() {
	__ractx.v8, __ractx.v9, __ractx.v10 = __ractx.v0.objects.get(__ractx.v6)
}
func (__ractx *_ra83daf2eaCtx) _ra83daf2eaCond7() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra83daf2eaCtx) _ra83daf2eaThen8() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = nil, false, __ractx.v10
		panic(_ra83daf2eaReturn)
	}
}
func (__ractx *_ra83daf2eaCtx) _ra83daf2eaIf6() {
	if __ractx._ra83daf2eaCond7() {
		__ractx._ra83daf2eaThen8()
	}
}
func (__ractx *_ra83daf2eaCtx) _ra83daf2eaCond10() bool {
	return !__ractx.v9
}
