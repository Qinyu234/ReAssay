package modelserver

import (
	"net/url"
	"strings"
)

func sameEndpoint(target *url.URL, endpoint *url.URL) (result1 bool) {
	__ractx := &_ra72589b8Ctx{v0: target, v1: endpoint}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra72589b8RecoverReturn(value)
	}()
	defer func() {
		_ra72589b8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra72589b8Ctx struct {
	v0     *url.URL
	v1     *url.URL
	t2     bool
	v3     string
	defers []func()
}

func (__ractx *_ra72589b8Ctx) _ra72589b8Cond2() bool {
	return __ractx.v0.Scheme != __ractx.v1.Scheme || !strings.EqualFold(__ractx.v0.Host, __ractx.v1.Host)
}
func (__ractx *_ra72589b8Ctx) _ra72589b8Then3() {
	{
		__ractx.t2 = false
		panic(_ra72589b8Return)
	}
}
func (__ractx *_ra72589b8Ctx) _ra72589b8If1() {
	if __ractx._ra72589b8Cond2() {
		__ractx._ra72589b8Then3()
	}
}
func (__ractx *_ra72589b8Ctx) _ra72589b8Step4() {
	__ractx.v3 = strings.TrimRight(__ractx.v1.Path, "/") + "/"
}
func (__ractx *_ra72589b8Ctx) execute() {
	__ractx._ra72589b8If1()
	__ractx._ra72589b8Step4()
	{
		__ractx.t2 = __ractx.v0.Path == strings.TrimRight(__ractx.v1.Path,
			"/") || strings.HasPrefix(__ractx.v0.Path, __ractx.v3)
		panic(_ra72589b8Return)
	}
}

var _ra72589b8Return = &struct{}{}

type _ra72589b8Loop struct {
	id        int
	breakLoop bool
}

func _ra72589b8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra72589b8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra72589b8Return {
		panic(value)
	}
}
func _ra72589b8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra72589b8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra72589b8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra72589b8Loop)
	if !_ra72589b8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra72589b8LoopMatches(signal _ra72589b8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra72589b8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
