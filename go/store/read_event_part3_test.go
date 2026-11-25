package store

import "reflect"

func (__ractx *_rab816ebf0Ctx) _rab816ebf0If33() {
	if __ractx._rab816ebf0Cond34() {
		__ractx._rab816ebf0Then35()
	}
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Cond38() bool {
	return __ractx.v7.Events[0].Read != nil || __ractx.v7.Events[2].Read != nil
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Step40() {
	__ractx.v0.Fatal("message events should not carry read credentials")
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Then39() {
	__ractx._rab816ebf0Step40()
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0If37() {
	if __ractx._rab816ebf0Cond38() {
		__ractx._rab816ebf0Then39()
	}
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Step41() {
	__ractx.v10 = __ractx.v7.Reads()
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Cond43() bool {
	return !reflect.DeepEqual(__ractx.v10, []ReadRef{__ractx.v4, __ractx.v5})
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Step45() {
	__ractx.v0.Fatalf("Reads() = %+v, want %+v", __ractx.v10, []ReadRef{__ractx.v4, __ractx.v5})
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Then44() {
	__ractx._rab816ebf0Step45()
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0If42() {
	if __ractx._rab816ebf0Cond43() {
		__ractx._rab816ebf0Then44()
	}
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Cond47() bool {
	return __ractx.v11 != 3
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0IfInit48() {
	__ractx.v11 = len(__ractx.v7.Messages())
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Step50() {
	__ractx.v0.Fatalf("Messages() = %d, read events should not be mixed in", __ractx.v11)
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Then49() {
	__ractx._rab816ebf0Step50()
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0If46() {
	__ractx._rab816ebf0IfInit48()
	if __ractx._rab816ebf0Cond47() {
		__ractx._rab816ebf0Then49()
	}
}
func (__ractx *_rab816ebf0Ctx) execute() {
	__ractx._rab816ebf0Step1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rab816ebf0Step2()
	__ractx._rab816ebf0If3()
	__ractx._rab816ebf0Step7()
	__ractx._rab816ebf0If8()
	__ractx._rab816ebf0Step13()
	__ractx._rab816ebf0If14()
	__ractx._rab816ebf0If18()
	__ractx._rab816ebf0Range22()
	__ractx._rab816ebf0If29()
	__ractx._rab816ebf0If33()
	__ractx._rab816ebf0If37()
	__ractx._rab816ebf0Step41()
	__ractx._rab816ebf0If42()
	__ractx._rab816ebf0If46()
}

var _rab816ebf0Return = &struct{}{}

type _rab816ebf0Loop struct {
	id        int
	breakLoop bool
}
