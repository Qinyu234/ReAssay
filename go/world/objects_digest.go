package world

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

func digestOf(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
func digestEqual(raw []byte, digest string) bool {
	return strings.EqualFold(digestOf(raw), digest)
}
func hasZstdMagic(data []byte) (result1 bool) {
	__ractx := &_ra98837ff5Ctx{v0: data}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra98837ff5RecoverReturn(value)
	}()
	defer func() {
		_ra98837ff5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra98837ff5Ctx struct {
	v0     []byte
	t1     bool
	defers []func()
}

func (__ractx *_ra98837ff5Ctx) execute() {
	{
		__ractx.t1 = _raAll(func() bool {
			return len(__ractx.v0) >= len(zstdMagic)
		}, func() bool {
			return __ractx.v0[0] ==
				zstdMagic[0]
		}, func() bool {
			return __ractx.v0[1] == zstdMagic[1]
		}, func() bool {
			return __ractx.v0[2] == zstdMagic[2]
		}, func() bool {
			return __ractx.v0[3] == zstdMagic[3]
		})
		panic(_ra98837ff5Return)
	}
}

var _ra98837ff5Return = &struct{}{}

type _ra98837ff5Loop struct {
	id        int
	breakLoop bool
}

func _ra98837ff5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra98837ff5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra98837ff5Return {
		panic(value)
	}
}
func _ra98837ff5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra98837ff5RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra98837ff5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra98837ff5Loop)
	if !_ra98837ff5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra98837ff5LoopMatches(signal _ra98837ff5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra98837ff5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra98837ff5Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
