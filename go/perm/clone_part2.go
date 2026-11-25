package perm

import "reassay/auth"

func (__ractx *_rab9251dfcCtx) execute() {
	__ractx._rab9251dfcIf1()
	__ractx._rab9251dfcStep4()
	__ractx._rab9251dfcRange5()
	__ractx._rab9251dfcIf12()
	{
		__ractx.t2 = __ractx.v3
		panic(_rab9251dfcReturn)
	}
}

var _rab9251dfcReturn = &struct{}{}

type _rab9251dfcLoop struct {
	id        int
	breakLoop bool
}

func _rab9251dfcRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab9251dfcRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab9251dfcReturn {
		panic(value)
	}
}
func _rab9251dfcRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab9251dfcRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab9251dfcRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab9251dfcLoop)
	if !_rab9251dfcLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab9251dfcLoopMatches(signal _rab9251dfcLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab9251dfcAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab9251dfcAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func cloneKinds(kinds []Kind) []Kind {
	if kinds == nil {
		return nil
	}
	cloned := make([]Kind, len(kinds))
	copy(cloned, kinds)
	return cloned
}
func cloneAuthOptions(opts auth.Options) auth.Options {
	return auth.Options{Read: cloneStrings(opts.Read),
		Write: cloneStrings(opts.Write), Exec: cloneStrings(opts.Exec),
		Net: opts.Net, MaxBytes: opts.MaxBytes, MaxAtoms: opts.MaxAtoms}
}
func cloneStrings(values []string) []string {
	if values == nil {
		return nil
	}
	cloned := make([]string, len(values))
	copy(cloned, values)
	return cloned
}
