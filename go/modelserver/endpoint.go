package modelserver

import (
	"net/url"
	"reassay/llm"
	"sync"
)

type endpointPolicy struct {
	base        *llm.Client
	rules       []endpointRule
	credentials map[string]string
	mu          sync.Mutex
	clients     map[string]*llm.Client
}

func (p *endpointPolicy) bind(provider string) (result1 *llm.Client, result2 string, result3 error) {
	__ractx := &_ra4f66ae64Ctx{v0: p, v1: provider}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		result3 = __ractx.t4
		_ra4f66ae64RecoverReturn(value)
	}()
	defer func() {
		_ra4f66ae64RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra4f66ae64Ctx struct {
	v0     *endpointPolicy
	v1     string
	t2     *llm.Client
	t3     string
	t4     error
	v5     string
	v6     *url.URL
	v7     error
	v8     *llm.Client
	defers []func()
}

func (__ractx *_ra4f66ae64Ctx) _ra4f66ae64Step1() {
	__ractx.v5 = providerEndpoint(__ractx.v1)
	__ractx.v6, __ractx.v7 = canonicalEndpoint(__ractx.v5)
}
func (__ractx *_ra4f66ae64Ctx) _ra4f66ae64Cond3() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra4f66ae64Ctx) _ra4f66ae64Then4() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, "", fail(errUpstream, "invalid provider endpoint: %v", __ractx.v7)
		panic(_ra4f66ae64Return)
	}
}
func (__ractx *_ra4f66ae64Ctx) _ra4f66ae64If2() {
	if __ractx._ra4f66ae64Cond3() {
		__ractx._ra4f66ae64Then4()
	}
}
func (__ractx *_ra4f66ae64Ctx) _ra4f66ae64Cond6() bool {
	return !__ractx.v0.allows(__ractx.v6)
}
func (__ractx *_ra4f66ae64Ctx) _ra4f66ae64Then7() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, "", fail(errInvalid, "provider endpoint %s is not allowlisted", __ractx.v6)
		panic(_ra4f66ae64Return)
	}
}
func (__ractx *_ra4f66ae64Ctx) _ra4f66ae64If5() {
	if __ractx._ra4f66ae64Cond6() {
		__ractx._ra4f66ae64Then7()
	}
}
func (__ractx *_ra4f66ae64Ctx) _ra4f66ae64Step8() {
	__ractx.v8, __ractx.v7 = __ractx.v0.clientFor(__ractx.v1, __ractx.v6)
}
func (__ractx *_ra4f66ae64Ctx) _ra4f66ae64Cond10() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra4f66ae64Ctx) _ra4f66ae64Then11() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, "", __ractx.v7
		panic(_ra4f66ae64Return)
	}
}
func (__ractx *_ra4f66ae64Ctx) _ra4f66ae64If9() {
	if __ractx._ra4f66ae64Cond10() {
		__ractx._ra4f66ae64Then11()
	}
}
