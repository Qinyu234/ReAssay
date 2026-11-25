package bash

var _ra1c2661d6Return = &struct{}{}

type _ra1c2661d6Loop struct {
	id        int
	breakLoop bool
}

func _ra1c2661d6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1c2661d6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1c2661d6Return {
		panic(value)
	}
}
func _ra1c2661d6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1c2661d6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1c2661d6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1c2661d6Loop)
	if !_ra1c2661d6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1c2661d6LoopMatches(signal _ra1c2661d6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1c2661d6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1c2661d6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func applyFilter(text string, filter stage) (result1 string, result2 error) {
	__ractx := &_ra5b25dafCtx{v0: text, v1: filter}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra5b25dafRecoverReturn(value)
	}()
	defer func() {
		_ra5b25dafRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5b25dafCtx struct {
	v0     string
	v1     stage
	t2     string
	t3     error
	v4     []string
	v5     []string
	v6     string
	v7     []string
	v8     []string
	v9     string
	v10    int
	v11    func()
	v12    string
	v13    []string
	v14    string
	v15    []string
	v16    []string
	v17    int
	defers []func()
	t19    string
	t20    []string
	t21    []string
	t22    []string
	t23    []int
	t24    wcMode
}

func (__ractx *_ra5b25dafCtx) _ra5b25dafStep1() {
	__ractx.v4 = splitTextLines(__ractx.v0)
}
