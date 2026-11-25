package world

func (__ractx *_raf36f5b1bCtx) _raf36f5b1bCase14() {
	if __ractx._raf36f5b1bCase2() {
		__ractx._raf36f5b1bCaseBody3()
		return
	} else {
		__ractx._raf36f5b1bCase13()
	}
}
func (__ractx *_raf36f5b1bCtx) _raf36f5b1bSwitch1() {
	__ractx.t5 = __ractx.v0.Kind
	__ractx._raf36f5b1bCase14()
}
func (__ractx *_raf36f5b1bCtx) execute() {
	__ractx._raf36f5b1bSwitch1()
}

var _raf36f5b1bReturn = &struct{}{}

type _raf36f5b1bLoop struct {
	id        int
	breakLoop bool
}

func _raf36f5b1bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf36f5b1bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf36f5b1bReturn {
		panic(value)
	}
}
func _raf36f5b1bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf36f5b1bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf36f5b1bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf36f5b1bLoop)
	if !_raf36f5b1bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf36f5b1bLoopMatches(signal _raf36f5b1bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf36f5b1bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf36f5b1bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (o Op) inverseSpliceEdit(w *World) (Op, error) {
	prior, err := w.ReadBytes(o.Path)
	if err != nil {
		return Op{}, err
	}
	if o.Kind == KindSplice {
		return o.inverseSplice(prior)
	}
	return o.inverseSpliceRestore(prior)
}
