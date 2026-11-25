package bash

type _ra7d67df8Ctx struct {
	v0     Mount
	v1     *step
	v2     string
	v3     string
	v4     string
	t5     *step
	t6     error
	v7     step
	v8     func(path string) (string, error)
	v9     int
	v10    string
	v11    string
	v12    error
	v13    Layer
	v14    bool
	v15    string
	v16    error
	v17    string
	v18    error
	v19    string
	v20    error
	v21    string
	v22    error
	v23    string
	v24    string
	v25    error
	v26    string
	defers []func()
	t28    stepKind
	t29    []string
}

func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step1() {
	__ractx.v7 = *__ractx.v1
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step2() {
	__ractx.v8 = func(path string) (string, error) {
		return __ractx.v0.Relative(__ractx.v2, path, path)
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Case4() bool {
	return _ra7d67df8Any(func() bool {
		return __ractx.t28 == stepEcho
	}, func() bool {
		return __ractx.t28 == stepPwd
	})
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8CaseBody5() {
	{
		__ractx.t5, __ractx.t6 = &__ractx.v7, nil
		panic(_ra7d67df8Return)
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Case6() bool {
	return __ractx.t28 == stepCat
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step8() {
	__ractx.v7.paths = make([]string, len(__ractx.v1.paths))
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8RangeValue10() {
	__ractx.t29 = __ractx.v1.paths
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step12() {
	__ractx.v11, __ractx.v12 = __ractx.v8(__ractx.v10)
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Cond14() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Then15() {
	{
		__ractx.t5, __ractx.t6 = nil, __ractx.v12
		panic(_ra7d67df8Return)
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8If13() {
	if __ractx._ra7d67df8Cond14() {
		__ractx._ra7d67df8Then15()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step16() {
	__ractx.v7.paths[__ractx.v9] = __ractx.v11
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Loop11() {
	__ractx._ra7d67df8Step12()
	__ractx._ra7d67df8If13()
	__ractx._ra7d67df8Step16()
}
