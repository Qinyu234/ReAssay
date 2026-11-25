package world

import (
	"fmt"

	"github.com/klauspost/compress/zstd"
)

func (__ractx *_raccf65cf0Ctx) _raccf65cf0Cond17() bool {
	return uint64(len(__ractx.v7)) > maxBlobRawBytes
}
func (__ractx *_raccf65cf0Ctx) _raccf65cf0Then18() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("zstd frame decompresses to more than %d bytes", maxBlobRawBytes)
		panic(_raccf65cf0Return)
	}
}
func (__ractx *_raccf65cf0Ctx) _raccf65cf0If16() {
	if __ractx._raccf65cf0Cond17() {
		__ractx._raccf65cf0Then18()
	}
}
func (__ractx *_raccf65cf0Ctx) execute() {
	{
		__ractx.v3 = *new(zstd.Header)
	}
	__ractx._raccf65cf0If1()
	__ractx._raccf65cf0If5()
	__ractx._raccf65cf0Step8()
	__ractx._raccf65cf0If9()
	__ractx._raccf65cf0Step12()
	__ractx._raccf65cf0If13()
	__ractx._raccf65cf0If16()
	{
		__ractx.t1, __ractx.t2 = __ractx.v7, nil
		panic(_raccf65cf0Return)
	}
}

var _raccf65cf0Return = &struct{}{}

type _raccf65cf0Loop struct {
	id        int
	breakLoop bool
}

func _raccf65cf0RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raccf65cf0RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raccf65cf0Return {
		panic(value)
	}
}
func _raccf65cf0RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raccf65cf0RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raccf65cf0RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raccf65cf0Loop)
	if !_raccf65cf0LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raccf65cf0LoopMatches(signal _raccf65cf0Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raccf65cf0All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raccf65cf0Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
