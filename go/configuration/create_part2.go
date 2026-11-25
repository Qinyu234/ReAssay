package configuration

import "time"

func (__ractx *_ra55f34c0eCtx) _ra55f34c0eStep15() {
	__ractx.v10 = time.Now().UnixMilli()
	__ractx.v2.Revision = 1
	__ractx.v2.CreatedAt = __ractx.v10
	__ractx.v11 = &configurationRecord{Configuration: Configuration{ID: __ractx.v8,
		Name: __ractx.v1, LatestRevision: 1, CreatedAt: __ractx.v10,
		UpdatedAt: __ractx.v10}, Revisions: []Revision{cloneRevision(__ractx.v2)}}
	__ractx.v0.configurations[__ractx.v8] = __ractx.v11
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eCond17() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eIfInit18() {
	__ractx.v12 = __ractx.v0.persistLocked()
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eStep20() {
	delete(__ractx.v0.configurations, __ractx.v8)
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eThen19() {
	__ractx._ra55f34c0eStep20()
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = Configuration{}, Revision{}, __ractx.v12
		panic(_ra55f34c0eReturn)
	}
}
func (__ractx *_ra55f34c0eCtx) _ra55f34c0eIf16() {
	__ractx._ra55f34c0eIfInit18()
	if __ractx._ra55f34c0eCond17() {
		__ractx._ra55f34c0eThen19()
	}
}
func (__ractx *_ra55f34c0eCtx) execute() {
	__ractx._ra55f34c0eIf1()
	__ractx._ra55f34c0eStep5()
	__ractx._ra55f34c0eIf6()
	__ractx._ra55f34c0eStep10()
	{
		deferFn := __ractx.v0.mu.Unlock
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra55f34c0eStep11()
	__ractx._ra55f34c0eIf12()
	__ractx._ra55f34c0eStep15()
	__ractx._ra55f34c0eIf16()
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = __ractx.v11.Configuration, cloneRevision(__ractx.v11.Revisions[0]), nil
		panic(_ra55f34c0eReturn)
	}
}

var _ra55f34c0eReturn = &struct{}{}

type _ra55f34c0eLoop struct {
	id        int
	breakLoop bool
}

func _ra55f34c0eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra55f34c0eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra55f34c0eReturn {
		panic(value)
	}
}
func _ra55f34c0eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra55f34c0eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra55f34c0eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra55f34c0eLoop)
	if !_ra55f34c0eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
