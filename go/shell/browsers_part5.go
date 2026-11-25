package shell

import "os/exec"

func _raf6789021RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf6789021RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf6789021Return {
		panic(value)
	}
}
func _raf6789021RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf6789021RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf6789021RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf6789021Loop)
	if !_raf6789021LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf6789021LoopMatches(signal _raf6789021Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf6789021All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf6789021Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func platformOpener(url string) (name, label string, args []string, ok bool) {
	__ractx := &_ra1ab17906Ctx{v0: url}
	defer func() {
		value := recover()
		name = __ractx.v1
		label = __ractx.v2
		args = __ractx.v3
		ok = __ractx.v4
		_ra1ab17906RecoverReturn(value)
	}()
	defer func() {
		_ra1ab17906RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra1ab17906Ctx struct {
	v0     string
	v1     string
	v2     string
	v3     []string
	v4     bool
	v5     string
	v6     error
	v7     string
	v8     error
	v9     string
	v10    error
	defers []func()
	t12    string
}

func (__ractx *_ra1ab17906Ctx) _ra1ab17906Case2() bool {
	return __ractx.t12 == "windows"
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906Cond5() bool {
	return __ractx.v6 == nil
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906IfInit6() {
	__ractx.v5, __ractx.v6 = exec.LookPath("cmd")
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906Then7() {
	{
		__ractx.v1, __ractx.v2, __ractx.v3, __ractx.v4 = __ractx.v5,
			"cmd start", []string{"/c", "start", "", __ractx.v0}, true
		panic(_ra1ab17906Return)
	}
}
