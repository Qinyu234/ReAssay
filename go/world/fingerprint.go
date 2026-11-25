package world

import (
	"fmt"
	"os"
)

type StateFingerprint struct {
	Digest string
	Paths  map[string]string
}

func (w *World) Fingerprint() (string, error) {
	fingerprint, err := w.ScanFingerprint()
	if err != nil {
		return "", err
	}
	return fingerprint.Digest, nil
}
func (w *World) ScanFingerprint() (result1 StateFingerprint, result2 error) {
	__ractx := &_ra80fb2409Ctx{v0: w}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra80fb2409RecoverReturn(value)
	}()
	defer func() {
		_ra80fb2409RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra80fb2409Ctx struct {
	v0     *World
	t1     StateFingerprint
	t2     error
	v3     os.FileInfo
	v4     error
	v5     map[string]string
	defers []func()
}

func (__ractx *_ra80fb2409Ctx) _ra80fb2409Step1() {
	__ractx.v3, __ractx.v4 = os.Lstat(__ractx.v0.state)
}
func (__ractx *_ra80fb2409Ctx) _ra80fb2409Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra80fb2409Ctx) _ra80fb2409Then4() {
	{
		__ractx.t1, __ractx.t2 = StateFingerprint{}, fmt.Errorf("state directory %s: %w", StateDir, __ractx.v4)
		panic(_ra80fb2409Return)
	}
}
func (__ractx *_ra80fb2409Ctx) _ra80fb2409If2() {
	if __ractx._ra80fb2409Cond3() {
		__ractx._ra80fb2409Then4()
	}
}
func (__ractx *_ra80fb2409Ctx) _ra80fb2409Cond6() bool {
	return !__ractx.v3.IsDir() || __ractx.v3.Mode()&os.ModeSymlink != 0
}
func (__ractx *_ra80fb2409Ctx) _ra80fb2409Then7() {
	{
		__ractx.t1, __ractx.t2 = StateFingerprint{},
			fmt.Errorf("state directory %s is not a real directory (%s): it may have"+" been replaced by a link or file",
				StateDir, __ractx.v3.Mode())
		panic(_ra80fb2409Return)
	}
}
func (__ractx *_ra80fb2409Ctx) _ra80fb2409If5() {
	if __ractx._ra80fb2409Cond6() {
		__ractx._ra80fb2409Then7()
	}
}
func (__ractx *_ra80fb2409Ctx) _ra80fb2409Step8() {
	__ractx.v5, __ractx.v4 = scanFingerprintPaths(__ractx.v0.state)
}
func (__ractx *_ra80fb2409Ctx) _ra80fb2409Cond10() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra80fb2409Ctx) _ra80fb2409Then11() {
	{
		__ractx.t1, __ractx.t2 = StateFingerprint{}, fmt.Errorf("scan state directory %s: %w", StateDir, __ractx.v4)
		panic(_ra80fb2409Return)
	}
}
func (__ractx *_ra80fb2409Ctx) _ra80fb2409If9() {
	if __ractx._ra80fb2409Cond10() {
		__ractx._ra80fb2409Then11()
	}
}
func (__ractx *_ra80fb2409Ctx) execute() {
	__ractx._ra80fb2409Step1()
	__ractx._ra80fb2409If2()
	__ractx._ra80fb2409If5()
	__ractx._ra80fb2409Step8()
	__ractx._ra80fb2409If9()
	{
		__ractx.t1, __ractx.t2 = StateFingerprint{Digest: foldFingerprint(__ractx.v5), Paths: __ractx.v5}, nil
		panic(_ra80fb2409Return)
	}
}
