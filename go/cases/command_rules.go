package cases

func matchesTest(lang string, argv []string) (result1 bool) {
	__ractx := &_rab965e78eCtx{v0: lang, v1: argv}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rab965e78eRecoverReturn(value)
	}()
	defer func() {
		_rab965e78eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab965e78eCtx struct {
	v0     string
	v1     []string
	t2     bool
	defers []func()
	t4     string
}

func (__ractx *_rab965e78eCtx) _rab965e78eCond2() bool {
	return len(__ractx.v1) < 2
}
func (__ractx *_rab965e78eCtx) _rab965e78eThen3() {
	{
		__ractx.t2 = false
		panic(_rab965e78eReturn)
	}
}
func (__ractx *_rab965e78eCtx) _rab965e78eIf1() {
	if __ractx._rab965e78eCond2() {
		__ractx._rab965e78eThen3()
	}
}
func (__ractx *_rab965e78eCtx) _rab965e78eCase5() bool {
	return __ractx.t4 == LanguageRust
}
func (__ractx *_rab965e78eCtx) _rab965e78eCaseBody6() {
	{
		__ractx.t2 = _raAll(func() bool {
			return __ractx.v1[0] == "cargo"
		}, func() bool {
			return __ractx.v1[1] == "test"
		}, func() bool {
			return hasArg(__ractx.v1, "--offline")
		})
		panic(_rab965e78eReturn)
	}
}
func (__ractx *_rab965e78eCtx) _rab965e78eCase7() bool {
	return __ractx.t4 == LanguageGo
}
func (__ractx *_rab965e78eCtx) _rab965e78eCaseBody8() {
	{
		__ractx.t2 = _raAll(func() bool {
			return __ractx.v1[0] == "go"
		}, func() bool {
			return __ractx.v1[1] == "test"
		}, func() bool {
			return hasArg(__ractx.v1, "./...")
		})
		panic(_rab965e78eReturn)
	}
}
func (__ractx *_rab965e78eCtx) _rab965e78eCase9() bool {
	return __ractx.t4 == LanguagePy
}
func (__ractx *_rab965e78eCtx) _rab965e78eCaseBody10() {
	{
		__ractx.t2 = isUVPythonTest(__ractx.v1)
		panic(_rab965e78eReturn)
	}
}
func (__ractx *_rab965e78eCtx) _rab965e78eCase11() bool {
	return __ractx.t4 == LanguageTS
}
func (__ractx *_rab965e78eCtx) _rab965e78eCaseBody12() {
	{
		__ractx.t2 = __ractx.v1[0] == "node" && hasArg(__ractx.v1, "--test")
		panic(_rab965e78eReturn)
	}
}
func (__ractx *_rab965e78eCtx) _rab965e78eSwitchDefault13() {
	{
		__ractx.t2 = false
		panic(_rab965e78eReturn)
	}
}
func (__ractx *_rab965e78eCtx) _rab965e78eCase14() {
	if __ractx._rab965e78eCase11() {
		__ractx._rab965e78eCaseBody12()
		return
	} else {
		__ractx._rab965e78eSwitchDefault13()
	}
}
