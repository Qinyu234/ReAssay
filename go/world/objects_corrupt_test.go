package world

import (
	"bytes"
	"os"
	"testing"
)

func TestObjectStoreRejectsTamperedZstdFrame(t *testing.T) {
	__ractx := &_ra2dad0adcCtx{v0: t}
	defer func() {
		value := recover()
		_ra2dad0adcRecoverReturn(value)
	}()
	defer func() {
		_ra2dad0adcRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2dad0adcCtx struct {
	v0     *testing.T
	v1     *World
	v2     []byte
	v3     string
	v4     error
	v5     string
	v6     []byte
	v7     error
	v8     []byte
	v9     bool
	defers []func()
}

func (__ractx *_ra2dad0adcCtx) _ra2dad0adcStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2 = bytes.Repeat([]byte("tamper me\n"), 1024)
	__ractx.v3, __ractx.v4 = __ractx.v1.objects.put(__ractx.v2)
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcStep5() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcThen4() {
	__ractx._ra2dad0adcStep5()
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcIf2() {
	if __ractx._ra2dad0adcCond3() {
		__ractx._ra2dad0adcThen4()
	}
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcStep6() {
	__ractx.v5 = __ractx.v1.objects.blobPath(__ractx.v3)
	__ractx.v6, __ractx.v4 = os.ReadFile(__ractx.v5)
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcCond8() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcStep10() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcThen9() {
	__ractx._ra2dad0adcStep10()
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcIf7() {
	if __ractx._ra2dad0adcCond8() {
		__ractx._ra2dad0adcThen9()
	}
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcCond12() bool {
	return !hasZstdMagic(__ractx.v6)
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcStep14() {
	__ractx.v0.Fatal("test precondition failed: this payload was not compressed")
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcThen13() {
	__ractx._ra2dad0adcStep14()
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcIf11() {
	if __ractx._ra2dad0adcCond12() {
		__ractx._ra2dad0adcThen13()
	}
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcStep15() {
	__ractx.v6[len(__ractx.v6)-1] ^= 0xff
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcCond17() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcIfInit18() {
	__ractx.v7 = os.WriteFile(__ractx.v5, __ractx.v6, 0o644)
}
