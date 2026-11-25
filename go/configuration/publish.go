package configuration

import "fmt"

func (s *Store) Publish(id string, expectedRevision int64,
	name string, content Revision) (result1 Configuration, result2 Revision, result3 error) {
	__ractx := &_ra171f944bCtx{v0: s, v1: id, v2: expectedRevision, v3: name, v4: content}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		result2 = __ractx.t6
		result3 = __ractx.t7
		_ra171f944bRecoverReturn(value)
	}()
	defer func() {
		_ra171f944bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra171f944bCtx struct {
	v0     *Store
	v1     string
	v2     int64
	v3     string
	v4     Revision
	t5     Configuration
	t6     Revision
	t7     error
	v8     *configurationRecord
	v9     bool
	v10    error
	v11    error
	v12    int64
	v13    int64
	v14    *configurationRecord
	v15    Revision
	v16    error
	defers []func()
	t18    []Revision
}

func (__ractx *_ra171f944bCtx) _ra171f944bStep1() {
	__ractx.v0.mu.Lock()
}
func (__ractx *_ra171f944bCtx) _ra171f944bStep2() {
	__ractx.v8, __ractx.v9 = __ractx.v0.configurations[__ractx.v1]
}
func (__ractx *_ra171f944bCtx) _ra171f944bCond4() bool {
	return !__ractx.v9
}
func (__ractx *_ra171f944bCtx) _ra171f944bThen5() {
	{
		__ractx.t5, __ractx.t6, __ractx.t7 = Configuration{}, Revision{}, fmt.Errorf("%w: %s", ErrNotFound, __ractx.v1)
		panic(_ra171f944bReturn)
	}
}
func (__ractx *_ra171f944bCtx) _ra171f944bIf3() {
	if __ractx._ra171f944bCond4() {
		__ractx._ra171f944bThen5()
	}
}
func (__ractx *_ra171f944bCtx) _ra171f944bCond7() bool {
	return __ractx.v8.LatestRevision != __ractx.v2
}
func (__ractx *_ra171f944bCtx) _ra171f944bThen8() {
	{
		__ractx.t5, __ractx.t6, __ractx.t7 = Configuration{},
			Revision{}, fmt.Errorf("%w: %s has revision %d, expected %d",
				ErrConflict, __ractx.v1, __ractx.v8.LatestRevision, __ractx.v2)
		panic(_ra171f944bReturn)
	}
}
func (__ractx *_ra171f944bCtx) _ra171f944bIf6() {
	if __ractx._ra171f944bCond7() {
		__ractx._ra171f944bThen8()
	}
}
func (__ractx *_ra171f944bCtx) _ra171f944bCond10() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra171f944bCtx) _ra171f944bIfInit11() {
	__ractx.v10 = validateName(__ractx.v3)
}
func (__ractx *_ra171f944bCtx) _ra171f944bThen12() {
	{
		__ractx.t5, __ractx.t6, __ractx.t7 = Configuration{}, Revision{}, __ractx.v10
		panic(_ra171f944bReturn)
	}
}
func (__ractx *_ra171f944bCtx) _ra171f944bIf9() {
	__ractx._ra171f944bIfInit11()
	if __ractx._ra171f944bCond10() {
		__ractx._ra171f944bThen12()
	}
}
