package world

import (
	"fmt"

	"github.com/klauspost/compress/zstd"
)

func decodeBlob(data []byte) (result1 []byte, result2 error) {
	__ractx := &_raccf65cf0Ctx{v0: data}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_raccf65cf0RecoverReturn(value)
	}()
	defer func() {
		_raccf65cf0RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raccf65cf0Ctx struct {
	v0     []byte
	t1     []byte
	t2     error
	v3     zstd.Header
	v4     error
	v5     *zstd.Decoder
	v6     error
	v7     []byte
	defers []func()
}

func (__ractx *_raccf65cf0Ctx) _raccf65cf0Cond2() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raccf65cf0Ctx) _raccf65cf0IfInit3() {
	__ractx.v4 = __ractx.v3.Decode(__ractx.v0)
}
func (__ractx *_raccf65cf0Ctx) _raccf65cf0Then4() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_raccf65cf0Return)
	}
}
func (__ractx *_raccf65cf0Ctx) _raccf65cf0If1() {
	__ractx._raccf65cf0IfInit3()
	if __ractx._raccf65cf0Cond2() {
		__ractx._raccf65cf0Then4()
	}
}
func (__ractx *_raccf65cf0Ctx) _raccf65cf0Cond6() bool {
	return !__ractx.v3.HasFCS || __ractx.v3.FrameContentSize > maxBlobRawBytes
}
func (__ractx *_raccf65cf0Ctx) _raccf65cf0Then7() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("zstd frame size is unbounded or exceeds %d bytes", maxBlobRawBytes)
		panic(_raccf65cf0Return)
	}
}
func (__ractx *_raccf65cf0Ctx) _raccf65cf0If5() {
	if __ractx._raccf65cf0Cond6() {
		__ractx._raccf65cf0Then7()
	}
}
func (__ractx *_raccf65cf0Ctx) _raccf65cf0Step8() {
	__ractx.v5, __ractx.v6 = blobDecoder()
}
func (__ractx *_raccf65cf0Ctx) _raccf65cf0Cond10() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raccf65cf0Ctx) _raccf65cf0Then11() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v6
		panic(_raccf65cf0Return)
	}
}
func (__ractx *_raccf65cf0Ctx) _raccf65cf0If9() {
	if __ractx._raccf65cf0Cond10() {
		__ractx._raccf65cf0Then11()
	}
}
func (__ractx *_raccf65cf0Ctx) _raccf65cf0Step12() {
	__ractx.v7, __ractx.v6 = __ractx.v5.DecodeAll(__ractx.v0, nil)
}
func (__ractx *_raccf65cf0Ctx) _raccf65cf0Cond14() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raccf65cf0Ctx) _raccf65cf0Then15() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v6
		panic(_raccf65cf0Return)
	}
}
func (__ractx *_raccf65cf0Ctx) _raccf65cf0If13() {
	if __ractx._raccf65cf0Cond14() {
		__ractx._raccf65cf0Then15()
	}
}
