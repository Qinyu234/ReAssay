package auth

func (__ractx *_ra5832754eCtx) execute() {
	__ractx._ra5832754eIf1()
	__ractx._ra5832754eIf4()
	__ractx._ra5832754eIf7()
	__ractx._ra5832754eIf10()
	__ractx._ra5832754eIf13()
	{
		__ractx.t2 = nil
		panic(_ra5832754eReturn)
	}
}

var _ra5832754eReturn = &struct{}{}

type _ra5832754eLoop struct {
	id        int
	breakLoop bool
}

func _ra5832754eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5832754eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5832754eReturn {
		panic(value)
	}
}
func _ra5832754eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5832754eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5832754eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5832754eLoop)
	if !_ra5832754eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5832754eLoopMatches(signal _ra5832754eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5832754eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5832754eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (r Rights) equal(other Rights) (result1 bool) {
	__ractx := &_raf06aae28Ctx{v0: r, v1: other}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_raf06aae28RecoverReturn(value)
	}()
	defer func() {
		_raf06aae28RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf06aae28Ctx struct {
	v0     Rights
	v1     Rights
	t2     bool
	defers []func()
}

func (__ractx *_raf06aae28Ctx) execute() {
	{
		__ractx.t2 = _raAll(func() bool {
			return __ractx.v0.net == __ractx.v1.net
		}, func() bool {
			return __ractx.v0.maxBytes == __ractx.v1.maxBytes
		}, func() bool {
			return __ractx.v0.maxAtoms ==
				__ractx.v1.maxAtoms
		}, func() bool {
			return equalStrings(__ractx.v0.read,
				__ractx.v1.read)
		}, func() bool {
			return equalStrings(__ractx.v0.write, __ractx.v1.write)
		}, func() bool {
			return equalStrings(__ractx.v0.exec, __ractx.v1.exec)
		})
		panic(_raf06aae28Return)
	}
}
