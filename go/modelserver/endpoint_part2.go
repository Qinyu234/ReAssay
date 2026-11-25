package modelserver

import (
	"net/url"
	"reassay/llm"
)

func (__ractx *_ra4f66ae64Ctx) execute() {
	__ractx._ra4f66ae64Step1()
	__ractx._ra4f66ae64If2()
	__ractx._ra4f66ae64If5()
	__ractx._ra4f66ae64Step8()
	__ractx._ra4f66ae64If9()
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = __ractx.v8, __ractx.v6.String(), nil
		panic(_ra4f66ae64Return)
	}
}

var _ra4f66ae64Return = &struct{}{}

type _ra4f66ae64Loop struct {
	id        int
	breakLoop bool
}

func _ra4f66ae64RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4f66ae64RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4f66ae64Return {
		panic(value)
	}
}
func _ra4f66ae64RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4f66ae64RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4f66ae64RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4f66ae64Loop)
	if !_ra4f66ae64LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4f66ae64LoopMatches(signal _ra4f66ae64Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4f66ae64All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4f66ae64Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func providerEndpoint(provider string) string {
	vendor, ok := llm.Vendors[provider]
	if ok {
		return vendor.BaseURL
	}
	return provider
}
func (p *endpointPolicy) allows(endpoint *url.URL) (result1 bool) {
	__ractx := &_ra9dfb04cCtx{v0: p, v1: endpoint}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra9dfb04cRecoverReturn(value)
	}()
	defer func() {
		_ra9dfb04cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra9dfb04cCtx struct {
	v0     *endpointPolicy
	v1     *url.URL
	t2     bool
	v3     string
	v4     endpointRule
	defers []func()
	t6     []endpointRule
}
