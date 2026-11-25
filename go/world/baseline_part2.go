package world

func (__ractx *_ra23b9b05dCtx) execute() {
	__ractx._ra23b9b05dStep1()
	__ractx._ra23b9b05dIf2()
	__ractx._ra23b9b05dIf5()
	{
		__ractx.v7 = *new(baselineDisk)
	}
	__ractx._ra23b9b05dIf8()
	{
		__ractx.t1, __ractx.t2, __ractx.t3, __ractx.t4 = &Snapshot{Files: __ractx.v7.Files}, __ractx.v7.Time, true, nil
		panic(_ra23b9b05dReturn)
	}
}

var _ra23b9b05dReturn = &struct{}{}

type _ra23b9b05dLoop struct {
	id        int
	breakLoop bool
}

func _ra23b9b05dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra23b9b05dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra23b9b05dReturn {
		panic(value)
	}
}
func _ra23b9b05dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra23b9b05dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra23b9b05dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra23b9b05dLoop)
	if !_ra23b9b05dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra23b9b05dLoopMatches(signal _ra23b9b05dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra23b9b05dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra23b9b05dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (w *World) SaveBaseline(snap *Snapshot) (result1 int64, result2 error) {
	__ractx := &_ra213d151Ctx{v0: w, v1: snap}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra213d151RecoverReturn(value)
	}()
	defer func() {
		_ra213d151RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra213d151Ctx struct {
	v0     *World
	v1     *Snapshot
	t2     int64
	t3     error
	v4     error
	v5     int64
	v6     []byte
	v7     error
	v8     string
	v9     error
	v10    error
	defers []func()
}
