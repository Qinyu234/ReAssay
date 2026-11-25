package cases

func allArgs(argv []string, wanted []string) bool {
	for _, want := range wanted {
		if !hasArg(argv, want) {
			return false
		}
	}
	return true
}
func hasArg(argv []string, want string) bool {
	for _, arg := range argv {
		if arg == want {
			return true
		}
	}
	return false
}
func safeRelative(path string) (result1 bool) {
	__ractx := &_ra6abfc1a5Ctx{v0: path}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra6abfc1a5RecoverReturn(value)
	}()
	defer func() {
		_ra6abfc1a5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra6abfc1a5Ctx struct {
	v0     string
	t1     bool
	v2     string
	defers []func()
}

func (__ractx *_ra6abfc1a5Ctx) _ra6abfc1a5Cond2() bool {
	return __ractx.v0 == "" || isAbsPath(__ractx.v0)
}
func (__ractx *_ra6abfc1a5Ctx) _ra6abfc1a5Then3() {
	{
		__ractx.t1 = false
		panic(_ra6abfc1a5Return)
	}
}
func (__ractx *_ra6abfc1a5Ctx) _ra6abfc1a5If1() {
	if __ractx._ra6abfc1a5Cond2() {
		__ractx._ra6abfc1a5Then3()
	}
}
func (__ractx *_ra6abfc1a5Ctx) _ra6abfc1a5Step4() {
	__ractx.v2 = cleanPath(__ractx.v0)
}
func (__ractx *_ra6abfc1a5Ctx) execute() {
	__ractx._ra6abfc1a5If1()
	__ractx._ra6abfc1a5Step4()
	{
		__ractx.t1 = _raAll(func() bool {
			return __ractx.v2 != "."
		}, func() bool {
			return __ractx.v2 != ".."
		}, func() bool {
			return !hasParentPrefix(__ractx.v2)
		})
		panic(_ra6abfc1a5Return)
	}
}

var _ra6abfc1a5Return = &struct{}{}

type _ra6abfc1a5Loop struct {
	id        int
	breakLoop bool
}

func _ra6abfc1a5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6abfc1a5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6abfc1a5Return {
		panic(value)
	}
}
func _ra6abfc1a5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6abfc1a5RecoverLoop(id, recover())
	}()
	fn()
	return
}
