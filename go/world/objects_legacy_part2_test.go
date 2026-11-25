package world

import "testing"

func (__ractx *_ra1fe408d5Ctx) execute() {
	__ractx._ra1fe408d5Step1()
	__ractx._ra1fe408d5If2()
	__ractx._ra1fe408d5If7()
	__ractx._ra1fe408d5Step12()
	__ractx._ra1fe408d5If13()
}

var _ra1fe408d5Return = &struct{}{}

type _ra1fe408d5Loop struct {
	id        int
	breakLoop bool
}

func _ra1fe408d5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1fe408d5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1fe408d5Return {
		panic(value)
	}
}
func _ra1fe408d5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1fe408d5RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1fe408d5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1fe408d5Loop)
	if !_ra1fe408d5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1fe408d5LoopMatches(signal _ra1fe408d5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1fe408d5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1fe408d5Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestObjectStoreReadsLegacyRawBlobWithMagicPrefix(t *testing.T) {
	__ractx := &_ra7e690e04Ctx{v0: t}
	defer func() {
		value := recover()
		_ra7e690e04RecoverReturn(value)
	}()
	defer func() {
		_ra7e690e04RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7e690e04Ctx struct {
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

func (__ractx *_ra7e690e04Ctx) _ra7e690e04Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2 = append(append([]byte{}, zstdMagic[:]...), []byte("this is not a zstd frame")...)
}
func (__ractx *_ra7e690e04Ctx) _ra7e690e04Step2() {
	__ractx.v3 = digestOf(__ractx.v2)
}
func (__ractx *_ra7e690e04Ctx) _ra7e690e04Step3() {
	__ractx.v4 = __ractx.v1.objects.blobPath(__ractx.v3)
}
