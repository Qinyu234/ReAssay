package configuration

func (s *Store) Create(name string, content Revision) (result1 Configuration, result2 Revision, result3 error) {
	__ractx := &_ra55f34c0eCtx{v0: s, v1: name, v2: content}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		result3 = __ractx.t5
		_ra55f34c0eRecoverReturn(value)
	}()
	defer func() {
		_ra55f34c0eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra55f34c0eCtx struct {
	v0     *Store
	v1     string
	v2     Revision
	t3     Configuration
	t4     Revision
	t5     error
	v6     error
	v7     error
	v8     string
	v9     error
	v10    int64
	v11    *configurationRecord
	v12    error
	defers []func()
}

func (__ractx *_ra55f34c0eCtx) _ra55f34c0eCond2() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eIfInit3() {
	__ractx.v6 = validateName(__ractx.v1)
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eThen4() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = Configuration{}, Revision{}, __ractx.v6
		panic(_ra55f34c0eReturn)
	}
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eIf1() {
	__ractx._ra55f34c0eIfInit3()
	if __ractx._ra55f34c0eCond2() {
		__ractx._ra55f34c0eThen4()
	}
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eStep5() {
	normalizeRevision(&__ractx.v2)
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eCond7() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eIfInit8() {
	__ractx.v7 = validateRevision(&__ractx.v2)
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eThen9() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = Configuration{}, Revision{}, __ractx.v7
		panic(_ra55f34c0eReturn)
	}
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eIf6() {
	__ractx._ra55f34c0eIfInit8()
	if __ractx._ra55f34c0eCond7() {
		__ractx._ra55f34c0eThen9()
	}
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eStep10() {
	__ractx.v0.mu.Lock()
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eStep11() {
	__ractx.v8, __ractx.v9 = __ractx.v0.newIDLocked()
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eCond13() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eThen14() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = Configuration{}, Revision{}, __ractx.v9
		panic(_ra55f34c0eReturn)
	}
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eIf12() {
	if __ractx._ra55f34c0eCond13() {
		__ractx._ra55f34c0eThen14()
	}
}
