package world

import "testing"

func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82Step18() {
	__ractx.v7 = fingerprintNow(__ractx.v0, __ractx.v1)
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82Cond20() bool {
	return __ractx.v4 == __ractx.v7
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82Step22() {
	__ractx.v0.Fatal("an empty directory and an empty file have the same fingerprint")
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82Then21() {
	__ractx._ra75ea7a82Step22()
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82If19() {
	if __ractx._ra75ea7a82Cond20() {
		__ractx._ra75ea7a82Then21()
	}
}
func (__ractx *_ra75ea7a82Ctx) execute() {
	__ractx._ra75ea7a82Step1()
	__ractx._ra75ea7a82If2()
	__ractx._ra75ea7a82Step7()
	__ractx._ra75ea7a82If8()
	__ractx._ra75ea7a82If13()
	__ractx._ra75ea7a82Step18()
	__ractx._ra75ea7a82If19()
}

var _ra75ea7a82Return = &struct{}{}

type _ra75ea7a82Loop struct {
	id        int
	breakLoop bool
}

func _ra75ea7a82RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra75ea7a82RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra75ea7a82Return {
		panic(value)
	}
}
func _ra75ea7a82RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra75ea7a82RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra75ea7a82RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra75ea7a82Loop)
	if !_ra75ea7a82LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra75ea7a82LoopMatches(signal _ra75ea7a82Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra75ea7a82All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra75ea7a82Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestScanFingerprintPathsAreSlashNormalized(t *testing.T) {
	__ractx := &_raa0e7b0d2Ctx{v0: t}
	defer func() {
		value := recover()
		_raa0e7b0d2RecoverReturn(value)
	}()
	defer func() {
		_raa0e7b0d2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
