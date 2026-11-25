package llm

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

type Client struct {
	HTTP *http.Client
	Key  func(provider string) (string, error)
}

func NewClient() *Client {
	return &Client{HTTP: &http.Client{Timeout: 180 * time.Second}}
}
func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}
func (c *Client) key(provider string, v Vendor) (result1 string, result2 error) {
	__ractx := &_rabfb158c1Ctx{v0: c, v1: provider, v2: v}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_rabfb158c1RecoverReturn(value)
	}()
	defer func() {
		_rabfb158c1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rabfb158c1Ctx struct {
	v0     *Client
	v1     string
	v2     Vendor
	t3     string
	t4     error
	v5     string
	defers []func()
}

func (__ractx *_rabfb158c1Ctx) _rabfb158c1Cond2() bool {
	return __ractx.v0.Key != nil
}
func (__ractx *_rabfb158c1Ctx) _rabfb158c1Then3() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v0.Key(__ractx.v1)
		panic(_rabfb158c1Return)
	}
}
func (__ractx *_rabfb158c1Ctx) _rabfb158c1If1() {
	if __ractx._rabfb158c1Cond2() {
		__ractx._rabfb158c1Then3()
	}
}
func (__ractx *_rabfb158c1Ctx) _rabfb158c1Cond5() bool {
	return __ractx.v2.Env == ""
}
func (__ractx *_rabfb158c1Ctx) _rabfb158c1Then6() {
	{
		__ractx.t3, __ractx.t4 = "", fmt.Errorf("vendor %s has no conventional key environment variable", __ractx.v1)
		panic(_rabfb158c1Return)
	}
}
func (__ractx *_rabfb158c1Ctx) _rabfb158c1If4() {
	if __ractx._rabfb158c1Cond5() {
		__ractx._rabfb158c1Then6()
	}
}
func (__ractx *_rabfb158c1Ctx) _rabfb158c1Step7() {
	__ractx.v5 = os.Getenv(__ractx.v2.Env)
}
func (__ractx *_rabfb158c1Ctx) _rabfb158c1Cond9() bool {
	return __ractx.v5 == ""
}
func (__ractx *_rabfb158c1Ctx) _rabfb158c1Then10() {
	{
		__ractx.t3, __ractx.t4 = "", fmt.Errorf("%s is not set (vendor %s)", __ractx.v2.Env, __ractx.v1)
		panic(_rabfb158c1Return)
	}
}
func (__ractx *_rabfb158c1Ctx) _rabfb158c1If8() {
	if __ractx._rabfb158c1Cond9() {
		__ractx._rabfb158c1Then10()
	}
}
func (__ractx *_rabfb158c1Ctx) execute() {
	__ractx._rabfb158c1If1()
	__ractx._rabfb158c1If4()
	__ractx._rabfb158c1Step7()
	__ractx._rabfb158c1If8()
	{
		__ractx.t3, __ractx.t4 = __ractx.v5, nil
		panic(_rabfb158c1Return)
	}
}
