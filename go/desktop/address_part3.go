package desktop

import (
	"errors"
	"fmt"
	"net"
)

func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00If5() {
	if __ractx._ra21ef8f00Cond6() {
		__ractx._ra21ef8f00Then7()
	}
}
func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00Cond9() bool {
	return __ractx.v3 == "localhost"
}
func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00Step11() {
	__ractx.v3 = "127.0.0.1"
}
func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00Then10() {
	__ractx._ra21ef8f00Step11()
}
func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00If8() {
	if __ractx._ra21ef8f00Cond9() {
		__ractx._ra21ef8f00Then10()
	}
}
func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00Step12() {
	__ractx.v6 = net.ParseIP(__ractx.v3)
}
func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00Cond14() bool {
	return __ractx.v6 == nil || !__ractx.v6.IsLoopback()
}
func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00Then15() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("desktop: address must use loopback")
		panic(_ra21ef8f00Return)
	}
}
func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00If13() {
	if __ractx._ra21ef8f00Cond14() {
		__ractx._ra21ef8f00Then15()
	}
}
func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00Step16() {
	__ractx.v7, __ractx.v5 = net.Listen("tcp", net.JoinHostPort(__ractx.v3, __ractx.v4))
}
func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00Cond18() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00Then19() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("desktop: listen: %w", __ractx.v5)
		panic(_ra21ef8f00Return)
	}
}
func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00If17() {
	if __ractx._ra21ef8f00Cond18() {
		__ractx._ra21ef8f00Then19()
	}
}
func (__ractx *_ra21ef8f00Ctx) execute() {
	__ractx._ra21ef8f00Step1()
	__ractx._ra21ef8f00If2()
	__ractx._ra21ef8f00If5()
	__ractx._ra21ef8f00If8()
	__ractx._ra21ef8f00Step12()
	__ractx._ra21ef8f00If13()
	__ractx._ra21ef8f00Step16()
	__ractx._ra21ef8f00If17()
	{
		__ractx.t1, __ractx.t2 = __ractx.v7, nil
		panic(_ra21ef8f00Return)
	}
}

var _ra21ef8f00Return = &struct{}{}

type _ra21ef8f00Loop struct {
	id        int
	breakLoop bool
}

func _ra21ef8f00RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra21ef8f00RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra21ef8f00Return {
		panic(value)
	}
}
