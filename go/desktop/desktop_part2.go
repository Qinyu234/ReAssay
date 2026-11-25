package desktop

import (
	"errors"
	"net"
	"net/url"
	"strconv"
)

func (__ractx *_ra96778897Ctx) _ra96778897Cond15() bool {
	return __ractx.v7 == nil || !__ractx.v7.IsLoopback()
}
func (__ractx *_ra96778897Ctx) _ra96778897Then16() {
	{
		__ractx.t1, __ractx.t2 = "", errors.New("desktop: address must use loopback")
		panic(_ra96778897Return)
	}
}
func (__ractx *_ra96778897Ctx) _ra96778897If14() {
	if __ractx._ra96778897Cond15() {
		__ractx._ra96778897Then16()
	}
}
func (__ractx *_ra96778897Ctx) execute() {
	__ractx._ra96778897Step1()
	__ractx._ra96778897If2()
	__ractx._ra96778897Step5()
	__ractx._ra96778897If6()
	__ractx._ra96778897If9()
	__ractx._ra96778897Step13()
	__ractx._ra96778897If14()
	{
		__ractx.t1, __ractx.t2 = (&url.URL{Scheme: "http",
			Host: net.JoinHostPort(__ractx.v3, strconv.Itoa(__ractx.v6)), Path: "/"}).String(), nil
		panic(_ra96778897Return)
	}
}

var _ra96778897Return = &struct{}{}

type _ra96778897Loop struct {
	id        int
	breakLoop bool
}

func _ra96778897RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra96778897RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra96778897Return {
		panic(value)
	}
}
func _ra96778897RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra96778897RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra96778897RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra96778897Loop)
	if !_ra96778897LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra96778897LoopMatches(signal _ra96778897Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra96778897All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra96778897Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func BrowserArgs(appURL string) []string {
	return []string{"--app=" + appURL}
}
