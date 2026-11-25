package hlc

import "fmt"

func (c *Clock) Observe(remote Stamp) (result1 Stamp, result2 error) {
	__ractx := &_rafb3e4b20Ctx{v0: c, v1: remote}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_rafb3e4b20RecoverReturn(value)
	}()
	defer func() {
		_rafb3e4b20RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rafb3e4b20Ctx struct {
	v0     *Clock
	v1     Stamp
	t2     Stamp
	t3     error
	v4     int64
	v5     int64
	v6     int64
	v7     uint64
	defers []func()
}

func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Step1() {
	__ractx.v0.mu.Lock()
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Step2() {
	__ractx.v4 = __ractx.v0.now().UnixMilli()
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Cond4() bool {
	return __ractx.v0.maxRemoteAhead >= 0 && __ractx.v1.Wall > __ractx.v4
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Cond7() bool {
	return __ractx.v5 > __ractx.v0.maxRemoteAhead
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20IfInit8() {
	__ractx.v5 = __ractx.v1.Wall - __ractx.v4
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Then9() {
	{
		__ractx.t2, __ractx.t3 = Stamp{},
			fmt.Errorf("%w: remote wall %d is %dms ahead of local physical time %d, limit %dms",
				ErrRemoteAhead, __ractx.v1.Wall, __ractx.v5, __ractx.v4, __ractx.v0.maxRemoteAhead)
		panic(_rafb3e4b20Return)
	}
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20If6() {
	__ractx._rafb3e4b20IfInit8()
	if __ractx._rafb3e4b20Cond7() {
		__ractx._rafb3e4b20Then9()
	}
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Then5() {
	__ractx._rafb3e4b20If6()
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20If3() {
	if __ractx._rafb3e4b20Cond4() {
		__ractx._rafb3e4b20Then5()
	}
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Step10() {
	__ractx.v6 = __ractx.v0.wall
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Cond12() bool {
	return __ractx.v1.Wall > __ractx.v6
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Step14() {
	__ractx.v6 = __ractx.v1.Wall
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Then13() {
	__ractx._rafb3e4b20Step14()
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20If11() {
	if __ractx._rafb3e4b20Cond12() {
		__ractx._rafb3e4b20Then13()
	}
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Cond16() bool {
	return __ractx.v4 > __ractx.v6
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Step18() {
	__ractx.v6 = __ractx.v4
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Then17() {
	__ractx._rafb3e4b20Step18()
}
