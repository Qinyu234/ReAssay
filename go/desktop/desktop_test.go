package desktop

import "testing"

func TestAppURL(t *testing.T) {
	__ractx := &_rad9d14ff6Ctx{v0: t}
	defer func() {
		value := recover()
		_rad9d14ff6RecoverReturn(value)
	}()
	defer func() {
		_rad9d14ff6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rad9d14ff6Ctx struct {
	v0 *testing.T
	v1 []struct {
		address string
		want    string
		wantErr bool
	}
	v2 struct {
		address string
		want    string
		wantErr bool
	}
	v3     string
	v4     error
	defers []func()
	t6     []struct {
		address string
		want    string
		wantErr bool
	}
}

func (__ractx *_rad9d14ff6Ctx) _rad9d14ff6Step1() {
	__ractx.v1 = []struct {
		address string
		want    string
		wantErr bool
	}{{"127.0.0.1:8791", "http://127.0.0.1:8791/", false},
		{"localhost:3000", "http://127.0.0.1:3000/", false},
		{"[::1]:8791", "http://[::1]:8791/", false}, {"0.0.0.0:8791",
			"", true}, {"192.168.1.8:8791", "", true}, {"example.com:8791",
			"", true}, {"127.0.0.1:0", "", true}, {"127.0.0.1:70000", "", true}, {"127.0.0.1", "", true}}
}
func (__ractx *_rad9d14ff6Ctx) _rad9d14ff6RangeValue3() {
	__ractx.t6 = __ractx.v1
}
func (__ractx *_rad9d14ff6Ctx) _rad9d14ff6Step5() {
	__ractx.v3, __ractx.v4 = AppURL(__ractx.v2.address)
}
func (__ractx *_rad9d14ff6Ctx) _rad9d14ff6Cond7() bool {
	return (__ractx.v4 != nil) != __ractx.v2.wantErr
}
func (__ractx *_rad9d14ff6Ctx) _rad9d14ff6Step9() {
	__ractx.v0.Fatalf("AppURL(%q) error = %v, wantErr %v", __ractx.v2.address, __ractx.v4, __ractx.v2.wantErr)
}
func (__ractx *_rad9d14ff6Ctx) _rad9d14ff6Then8() {
	__ractx._rad9d14ff6Step9()
}
func (__ractx *_rad9d14ff6Ctx) _rad9d14ff6If6() {
	if __ractx._rad9d14ff6Cond7() {
		__ractx._rad9d14ff6Then8()
	}
}
func (__ractx *_rad9d14ff6Ctx) _rad9d14ff6Cond11() bool {
	return __ractx.v3 != __ractx.v2.want
}
func (__ractx *_rad9d14ff6Ctx) _rad9d14ff6Step13() {
	__ractx.v0.Fatalf("AppURL(%q) = %q, want %q", __ractx.v2.address, __ractx.v3, __ractx.v2.want)
}
func (__ractx *_rad9d14ff6Ctx) _rad9d14ff6Then12() {
	__ractx._rad9d14ff6Step13()
}
func (__ractx *_rad9d14ff6Ctx) _rad9d14ff6If10() {
	if __ractx._rad9d14ff6Cond11() {
		__ractx._rad9d14ff6Then12()
	}
}
func (__ractx *_rad9d14ff6Ctx) _rad9d14ff6Loop4() {
	__ractx._rad9d14ff6Step5()
	__ractx._rad9d14ff6If6()
	__ractx._rad9d14ff6If10()
}
