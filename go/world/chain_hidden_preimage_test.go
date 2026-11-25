package world

import (
	"bytes"
	"crypto/sha256"
	"testing"
)

func TestRmUndoRejectsTamperedHiddenPreImage(t *testing.T) {
	__ractx := &_ra4edad71eCtx{v0: t}
	defer func() {
		value := recover()
		_ra4edad71eRecoverReturn(value)
	}()
	defer func() {
		_ra4edad71eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra4edad71eCtx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     error
	v5     Pair
	v6     error
	v7     string
	v8     error
	v9     error
	v10    bool
	v11    []byte
	v12    []Record
	v13    error
	defers []func()
}

func (__ractx *_ra4edad71eCtx) _ra4edad71eStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eStep5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eThen4() {
	__ractx._ra4edad71eStep5()
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eIf2() {
	if __ractx._ra4edad71eCond3() {
		__ractx._ra4edad71eThen4()
	}
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eCond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eIfInit8() {
	__ractx.v4 = __ractx.v1.WriteBytes("a.txt", []byte("original\n"))
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eStep10() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eThen9() {
	__ractx._ra4edad71eStep10()
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eIf6() {
	__ractx._ra4edad71eIfInit8()
	if __ractx._ra4edad71eCond7() {
		__ractx._ra4edad71eThen9()
	}
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eStep11() {
	__ractx.v5, __ractx.v3 = applyOpPair(__ractx.v1, Op{Kind: KindRm, Path: "a.txt"})
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eCond13() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eStep15() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eThen14() {
	__ractx._ra4edad71eStep15()
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eIf12() {
	if __ractx._ra4edad71eCond13() {
		__ractx._ra4edad71eThen14()
	}
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eCond17() bool {
	return !bytes.Equal(__ractx.v5.Inverse.Pre, func() []byte {
		sum := sha256.Sum256([]byte("original\n"))
		return sum[:]
	}())
}
