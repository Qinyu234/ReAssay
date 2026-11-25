package modelserver

import (
	"net/url"
	"strings"
)

func canonicalEndpoint(value string) (*url.URL, error) {
	endpoint, err := url.Parse(strings.TrimSpace(value))
	if err != nil {
		return nil, fail(errInvalid, "invalid provider endpoint: %v", err)
	}
	if !validEndpointURL(endpoint) {
		return nil, fail(errInvalid, "provider endpoint must be an absolute HTTP(S) URL")
	}
	endpoint.Host = strings.ToLower(endpoint.Host)
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + "/"
	endpoint.RawPath = ""
	return endpoint, nil
}
func validEndpointURL(endpoint *url.URL) (result1 bool) {
	__ractx := &_ra47180912Ctx{v0: endpoint}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra47180912RecoverReturn(value)
	}()
	defer func() {
		_ra47180912RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra47180912Ctx struct {
	v0     *url.URL
	t1     bool
	v2     []bool
	v3     bool
	defers []func()
	t5     []bool
}

func (__ractx *_ra47180912Ctx) _ra47180912Step1() {
	__ractx.v2 = []bool{__ractx.v0.Scheme == "http" || __ractx.v0.Scheme == "https",
		__ractx.v0.Hostname() != "", __ractx.v0.User == nil, __ractx.v0.RawQuery == "", __ractx.v0.Fragment == ""}
}
func (__ractx *_ra47180912Ctx) _ra47180912RangeValue3() {
	__ractx.t5 = __ractx.v2
}
func (__ractx *_ra47180912Ctx) _ra47180912Cond6() bool {
	return !__ractx.v3
}
func (__ractx *_ra47180912Ctx) _ra47180912Then7() {
	{
		__ractx.t1 = false
		panic(_ra47180912Return)
	}
}
func (__ractx *_ra47180912Ctx) _ra47180912If5() {
	if __ractx._ra47180912Cond6() {
		__ractx._ra47180912Then7()
	}
}
func (__ractx *_ra47180912Ctx) _ra47180912Loop4() {
	__ractx._ra47180912If5()
}
func (__ractx *_ra47180912Ctx) _ra47180912Range2() {
	__ractx._ra47180912RangeValue3()
	for _, __ractx.v3 = range __ractx.t5 {
		if _ra47180912RunLoop(1, func() {
			__ractx._ra47180912Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra47180912Ctx) execute() {
	__ractx._ra47180912Step1()
	__ractx._ra47180912Range2()
	{
		__ractx.t1 = true
		panic(_ra47180912Return)
	}
}

var _ra47180912Return = &struct{}{}

type _ra47180912Loop struct {
	id        int
	breakLoop bool
}

func _ra47180912RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
