package world

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestObjectStoreReadsLegacyRawBlob(t *testing.T) {
	__ractx := &_ra1fe408d5Ctx{v0: t}
	defer func() {
		value := recover()
		_ra1fe408d5RecoverReturn(value)
	}()
	defer func() {
		_ra1fe408d5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra1fe408d5Ctx struct {
	v0     *testing.T
	v1     *World
	v2     []byte
	v3     string
	v4     string
	v5     error
	v6     error
	v7     []byte
	v8     bool
	v9     error
	defers []func()
}

func (__ractx *_ra1fe408d5Ctx) _ra1fe408d5Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2 = []byte("legacy pre-image\n")
	__ractx.v3 = digestOf(__ractx.v2)
	__ractx.v4 = __ractx.v1.objects.blobPath(__ractx.v3)
}
func (__ractx *_ra1fe408d5Ctx) _ra1fe408d5Cond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra1fe408d5Ctx) _ra1fe408d5IfInit4() {
	__ractx.v5 = os.MkdirAll(filepath.Dir(__ractx.v4), 0o755)
}
func (__ractx *_ra1fe408d5Ctx) _ra1fe408d5Step6() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra1fe408d5Ctx) _ra1fe408d5Then5() {
	__ractx._ra1fe408d5Step6()
}
func (__ractx *_ra1fe408d5Ctx) _ra1fe408d5If2() {
	__ractx._ra1fe408d5IfInit4()
	if __ractx._ra1fe408d5Cond3() {
		__ractx._ra1fe408d5Then5()
	}
}
func (__ractx *_ra1fe408d5Ctx) _ra1fe408d5Cond8() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra1fe408d5Ctx) _ra1fe408d5IfInit9() {
	__ractx.v6 = os.WriteFile(__ractx.v4, __ractx.v2, 0o644)
}
func (__ractx *_ra1fe408d5Ctx) _ra1fe408d5Step11() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra1fe408d5Ctx) _ra1fe408d5Then10() {
	__ractx._ra1fe408d5Step11()
}
func (__ractx *_ra1fe408d5Ctx) _ra1fe408d5If7() {
	__ractx._ra1fe408d5IfInit9()
	if __ractx._ra1fe408d5Cond8() {
		__ractx._ra1fe408d5Then10()
	}
}
func (__ractx *_ra1fe408d5Ctx) _ra1fe408d5Step12() {
	__ractx.v7, __ractx.v8, __ractx.v9 = __ractx.v1.objects.get(__ractx.v3)
}
func (__ractx *_ra1fe408d5Ctx) _ra1fe408d5Cond14() bool {
	return _raAny(func() bool {
		return __ractx.v9 != nil
	}, func() bool {
		return !__ractx.v8
	}, func() bool {
		return !bytes.Equal(__ractx.v7, __ractx.v2)
	})
}
func (__ractx *_ra1fe408d5Ctx) _ra1fe408d5Step16() {
	__ractx.v0.Fatalf("legacy-format blob cannot be read back: got=%q ok=%v err=%v", __ractx.v7, __ractx.v8, __ractx.v9)
}
func (__ractx *_ra1fe408d5Ctx) _ra1fe408d5Then15() {
	__ractx._ra1fe408d5Step16()
}
func (__ractx *_ra1fe408d5Ctx) _ra1fe408d5If13() {
	if __ractx._ra1fe408d5Cond14() {
		__ractx._ra1fe408d5Then15()
	}
}
