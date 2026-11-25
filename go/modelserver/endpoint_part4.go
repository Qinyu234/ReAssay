package modelserver

import (
	"net/url"
	"reassay/llm"
)

func _ra9dfb04cLoopMatches(signal _ra9dfb04cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9dfb04cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9dfb04cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (p *endpointPolicy) clientFor(provider string, endpoint *url.URL) (*llm.Client, error) {
	key := endpoint.String()
	p.mu.Lock()
	defer p.mu.Unlock()
	if client, ok := p.clients[key]; ok {
		return client, nil
	}
	secret, err := p.credentialFor(provider, key)
	if err != nil {
		return nil, err
	}
	client := &llm.Client{HTTP: p.httpClientFor(endpoint), Key: func(string) (string, error) {
		return secret, nil
	}}
	p.clients[key] = client
	return client, nil
}
func (p *endpointPolicy) credentialFor(provider, endpoint string) (result1 string, result2 error) {
	__ractx := &_ra1aa4d4e0Ctx{v0: p, v1: provider, v2: endpoint}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_ra1aa4d4e0RecoverReturn(value)
	}()
	defer func() {
		_ra1aa4d4e0RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra1aa4d4e0Ctx struct {
	v0     *endpointPolicy
	v1     string
	v2     string
	t3     string
	t4     error
	v5     string
	v6     bool
	v7     string
	v8     string
	defers []func()
}

func (__ractx *_ra1aa4d4e0Ctx) _ra1aa4d4e0Cond2() bool {
	return __ractx.v6
}
func (__ractx *_ra1aa4d4e0Ctx) _ra1aa4d4e0IfInit3() {
	__ractx.v5, __ractx.v6 = __ractx.v0.credentials[__ractx.v2]
}
func (__ractx *_ra1aa4d4e0Ctx) _ra1aa4d4e0Then4() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v5, nil
		panic(_ra1aa4d4e0Return)
	}
}
func (__ractx *_ra1aa4d4e0Ctx) _ra1aa4d4e0If1() {
	__ractx._ra1aa4d4e0IfInit3()
	if __ractx._ra1aa4d4e0Cond2() {
		__ractx._ra1aa4d4e0Then4()
	}
}
func (__ractx *_ra1aa4d4e0Ctx) _ra1aa4d4e0Cond6() bool {
	return __ractx.v0.base.Key != nil
}
func (__ractx *_ra1aa4d4e0Ctx) _ra1aa4d4e0Then7() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v0.base.Key(__ractx.v1)
		panic(_ra1aa4d4e0Return)
	}
}
func (__ractx *_ra1aa4d4e0Ctx) _ra1aa4d4e0If5() {
	if __ractx._ra1aa4d4e0Cond6() {
		__ractx._ra1aa4d4e0Then7()
	}
}
func (__ractx *_ra1aa4d4e0Ctx) _ra1aa4d4e0Step8() {
	__ractx.v7 = credentialEnv(__ractx.v1)
}
