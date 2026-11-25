package world

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"strings"
)

func verifyPreImage(content []byte, o Op) error {
	sum := sha256.Sum256(content)
	if !bytes.Equal(sum[:], o.Pre) {
		return fmt.Errorf("%w: %s", ErrHiddenDigestMismatch, o.Path)
	}
	return nil
}
func readHiddenBytes(w *World, relative string) (result1 []byte, result2 error) {
	__ractx := &_ra5f263175Ctx{v0: w, v1: relative}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra5f263175RecoverReturn(value)
	}()
	defer func() {
		_ra5f263175RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5f263175Ctx struct {
	v0     *World
	v1     string
	t2     []byte
	t3     error
	v4     []string
	v5     string
	v6     string
	v7     string
	v8     error
	defers []func()
	t10    []string
	t11    []string
}

func (__ractx *_ra5f263175Ctx) _ra5f263175Step1() {
	__ractx.v4 = strings.FieldsFunc(__ractx.v1, func(r rune) bool {
		return r == '/'
	})
}
func (__ractx *_ra5f263175Ctx) _ra5f263175Cond3() bool {
	return len(__ractx.v4) == 0
}
func (__ractx *_ra5f263175Ctx) _ra5f263175Then4() {
	{
		__ractx.t2, __ractx.t3 = nil, ErrInvalidPath
		panic(_ra5f263175Return)
	}
}
func (__ractx *_ra5f263175Ctx) _ra5f263175If2() {
	if __ractx._ra5f263175Cond3() {
		__ractx._ra5f263175Then4()
	}
}
func (__ractx *_ra5f263175Ctx) _ra5f263175RangeValue6() {
	__ractx.t10 = __ractx.v4
}
func (__ractx *_ra5f263175Ctx) _ra5f263175Cond9() bool {
	return !validSegment(__ractx.v5)
}
func (__ractx *_ra5f263175Ctx) _ra5f263175Then10() {
	{
		__ractx.t2, __ractx.t3 = nil, ErrInvalidPath
		panic(_ra5f263175Return)
	}
}
func (__ractx *_ra5f263175Ctx) _ra5f263175If8() {
	if __ractx._ra5f263175Cond9() {
		__ractx._ra5f263175Then10()
	}
}
func (__ractx *_ra5f263175Ctx) _ra5f263175Loop7() {
	__ractx._ra5f263175If8()
}
func (__ractx *_ra5f263175Ctx) _ra5f263175Range5() {
	__ractx._ra5f263175RangeValue6()
	for _, __ractx.v5 = range __ractx.t10 {
		if _ra5f263175RunLoop(1, func() {
			__ractx._ra5f263175Loop7()
		}) {
			return
		}
	}
}
func (__ractx *_ra5f263175Ctx) _ra5f263175Step11() {
	__ractx.v6 = filepath.Join(__ractx.v0.State(), "hidden")
}
func (__ractx *_ra5f263175Ctx) _ra5f263175RangeValue13() {
	__ractx.t11 = __ractx.v4
}
func (__ractx *_ra5f263175Ctx) _ra5f263175Step15() {
	__ractx.v6 = filepath.Join(__ractx.v6, __ractx.v7)
}
func (__ractx *_ra5f263175Ctx) _ra5f263175Loop14() {
	__ractx._ra5f263175Step15()
}
