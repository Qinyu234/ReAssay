package llm

import (
	"fmt"
	"io"
	"net/http"
)

func httpClient(c *Client) *http.Client {
	if c == nil {
		return http.DefaultClient
	}
	return c.httpClient()
}
func exchange(httpReq *http.Request, hc *http.Client, provider string) (result1 []byte, result2 error) {
	__ractx := &_ra897110e1Ctx{v0: httpReq, v1: hc, v2: provider}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_ra897110e1RecoverReturn(value)
	}()
	defer func() {
		_ra897110e1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra897110e1Ctx struct {
	v0     *http.Request
	v1     *http.Client
	v2     string
	t3     []byte
	t4     error
	v5     *http.Response
	v6     error
	v7     []byte
	defers []func()
}

func (__ractx *_ra897110e1Ctx) _ra897110e1Step1() {
	__ractx.v5, __ractx.v6 = __ractx.v1.Do(__ractx.v0)
}
func (__ractx *_ra897110e1Ctx) _ra897110e1Cond3() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra897110e1Ctx) _ra897110e1Then4() {
	{
		__ractx.t3, __ractx.t4 = nil, __ractx.v6
		panic(_ra897110e1Return)
	}
}
func (__ractx *_ra897110e1Ctx) _ra897110e1If2() {
	if __ractx._ra897110e1Cond3() {
		__ractx._ra897110e1Then4()
	}
}
func (__ractx *_ra897110e1Ctx) _ra897110e1Step5() {
	__ractx.v7, __ractx.v6 = io.ReadAll(io.LimitReader(__ractx.v5.Body, 8<<20))
}
func (__ractx *_ra897110e1Ctx) _ra897110e1Cond7() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra897110e1Ctx) _ra897110e1Then8() {
	{
		__ractx.t3, __ractx.t4 = nil, __ractx.v6
		panic(_ra897110e1Return)
	}
}
func (__ractx *_ra897110e1Ctx) _ra897110e1If6() {
	if __ractx._ra897110e1Cond7() {
		__ractx._ra897110e1Then8()
	}
}
func (__ractx *_ra897110e1Ctx) _ra897110e1Cond10() bool {
	return __ractx.v5.StatusCode/100 != 2
}
func (__ractx *_ra897110e1Ctx) _ra897110e1Then11() {
	{
		__ractx.t3, __ractx.t4 = nil, fmt.Errorf("%s %s: %s", __ractx.v2, __ractx.v5.Status, snippet(__ractx.v7))
		panic(_ra897110e1Return)
	}
}
func (__ractx *_ra897110e1Ctx) _ra897110e1If9() {
	if __ractx._ra897110e1Cond10() {
		__ractx._ra897110e1Then11()
	}
}
