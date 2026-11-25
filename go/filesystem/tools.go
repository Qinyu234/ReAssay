package filesystem

import "time"

const (
	readDefaultLimit = 2000
	readMaxLines     = 2000
	readMaxBytes     = 100 * 1024
)

func (m *Manager) Read(path string, offset, limit int) (result1 Reply) {
	__ractx := &_ra3108017eCtx{v0: m, v1: path, v2: offset, v3: limit}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_ra3108017eRecoverReturn(value)
	}()
	defer func() {
		_ra3108017eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra3108017eCtx struct {
	v0     *Manager
	v1     string
	v2     int
	v3     int
	t4     Reply
	v5     time.Time
	v6     string
	v7     error
	v8     string
	v9     string
	v10    int
	v11    Read
	defers []func()
}

func (__ractx *_ra3108017eCtx) _ra3108017eStep1() {
	__ractx.v5 = time.Now()
}
func (__ractx *_ra3108017eCtx) _ra3108017eCond3() bool {
	return __ractx.v2 <= 0
}
func (__ractx *_ra3108017eCtx) _ra3108017eStep5() {
	__ractx.v2 = 1
}
func (__ractx *_ra3108017eCtx) _ra3108017eThen4() {
	__ractx._ra3108017eStep5()
}
func (__ractx *_ra3108017eCtx) _ra3108017eIf2() {
	if __ractx._ra3108017eCond3() {
		__ractx._ra3108017eThen4()
	}
}
func (__ractx *_ra3108017eCtx) _ra3108017eCond7() bool {
	return __ractx.v3 <= 0
}
func (__ractx *_ra3108017eCtx) _ra3108017eStep9() {
	__ractx.v3 = readDefaultLimit
}
func (__ractx *_ra3108017eCtx) _ra3108017eThen8() {
	__ractx._ra3108017eStep9()
}
func (__ractx *_ra3108017eCtx) _ra3108017eIf6() {
	if __ractx._ra3108017eCond7() {
		__ractx._ra3108017eThen8()
	}
}
func (__ractx *_ra3108017eCtx) _ra3108017eCond11() bool {
	return __ractx.v3 > readMaxLines
}
func (__ractx *_ra3108017eCtx) _ra3108017eStep13() {
	__ractx.v3 = readMaxLines
}
func (__ractx *_ra3108017eCtx) _ra3108017eThen12() {
	__ractx._ra3108017eStep13()
}
func (__ractx *_ra3108017eCtx) _ra3108017eIf10() {
	if __ractx._ra3108017eCond11() {
		__ractx._ra3108017eThen12()
	}
}
func (__ractx *_ra3108017eCtx) _ra3108017eStep14() {
	__ractx.v0.barrier()
	__ractx.v0.rw.RLock()
}
func (__ractx *_ra3108017eCtx) _ra3108017eStep15() {
	__ractx.v6, __ractx.v7 = __ractx.v0.world.Read(__ractx.v1)
}
