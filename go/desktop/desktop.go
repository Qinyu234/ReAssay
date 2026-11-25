package desktop

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
)

type Config struct {
	StaticDir     string
	Addr          string
	NoBrowser     bool
	Handler       http.Handler
	Stdout        io.Writer
	Stderr        io.Writer
	FindBrowser   func() (string, error)
	LaunchBrowser func(string, []string) error
}

func Handler(staticDir string) http.Handler {
	return http.FileServer(http.Dir(staticDir))
}
func AppURL(address string) (result1 string, result2 error) {
	__ractx := &_ra96778897Ctx{v0: address}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra96778897RecoverReturn(value)
	}()
	defer func() {
		_ra96778897RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra96778897Ctx struct {
	v0     string
	t1     string
	t2     error
	v3     string
	v4     string
	v5     error
	v6     int
	v7     net.IP
	defers []func()
}

func (__ractx *_ra96778897Ctx) _ra96778897Step1() {
	__ractx.v3, __ractx.v4, __ractx.v5 = net.SplitHostPort(__ractx.v0)
}
func (__ractx *_ra96778897Ctx) _ra96778897Cond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra96778897Ctx) _ra96778897Then4() {
	{
		__ractx.t1, __ractx.t2 = "", fmt.Errorf("desktop: invalid address: %w", __ractx.v5)
		panic(_ra96778897Return)
	}
}
func (__ractx *_ra96778897Ctx) _ra96778897If2() {
	if __ractx._ra96778897Cond3() {
		__ractx._ra96778897Then4()
	}
}
func (__ractx *_ra96778897Ctx) _ra96778897Step5() {
	__ractx.v6, __ractx.v5 = strconv.Atoi(__ractx.v4)
}
func (__ractx *_ra96778897Ctx) _ra96778897Cond7() bool {
	return _raAny(func() bool {
		return __ractx.v5 != nil
	}, func() bool {
		return __ractx.v6 < 1
	}, func() bool {
		return __ractx.v6 > 65535
	})
}
func (__ractx *_ra96778897Ctx) _ra96778897Then8() {
	{
		__ractx.t1, __ractx.t2 = "", errors.New("desktop: invalid port")
		panic(_ra96778897Return)
	}
}
func (__ractx *_ra96778897Ctx) _ra96778897If6() {
	if __ractx._ra96778897Cond7() {
		__ractx._ra96778897Then8()
	}
}
func (__ractx *_ra96778897Ctx) _ra96778897Cond10() bool {
	return __ractx.v3 == "localhost"
}
func (__ractx *_ra96778897Ctx) _ra96778897Step12() {
	__ractx.v3 = "127.0.0.1"
}
func (__ractx *_ra96778897Ctx) _ra96778897Then11() {
	__ractx._ra96778897Step12()
}
func (__ractx *_ra96778897Ctx) _ra96778897If9() {
	if __ractx._ra96778897Cond10() {
		__ractx._ra96778897Then11()
	}
}
func (__ractx *_ra96778897Ctx) _ra96778897Step13() {
	__ractx.v7 = net.ParseIP(__ractx.v3)
}
