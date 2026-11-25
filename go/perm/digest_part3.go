package perm

import (
	"encoding/binary"
	"encoding/hex"
	"hash"
)

func (__ractx *_ra17b01b00Ctx) execute() {
	__ractx._ra17b01b00Step1()
	__ractx._ra17b01b00Range2()
	__ractx._ra17b01b00Step6()
	__ractx._ra17b01b00If7()
	__ractx._ra17b01b00Step13()
	__ractx._ra17b01b00If14()
	__ractx._ra17b01b00Step20()
	__ractx._ra17b01b00Range21()
	{
		__ractx.t1 = hex.EncodeToString(__ractx.v2.Sum(nil))
		panic(_ra17b01b00Return)
	}
}

var _ra17b01b00Return = &struct{}{}

type _ra17b01b00Loop struct {
	id        int
	breakLoop bool
}

func _ra17b01b00RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra17b01b00RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra17b01b00Return {
		panic(value)
	}
}
func _ra17b01b00RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra17b01b00RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra17b01b00RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra17b01b00Loop)
	if !_ra17b01b00LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra17b01b00LoopMatches(signal _ra17b01b00Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra17b01b00All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra17b01b00Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func writeDigestString(w hash.Hash, value string) {
	var size [8]byte
	binary.BigEndian.PutUint64(size[:], uint64(len(value)))
	w.Write(size[:])
	w.Write([]byte(value))
}
func writeDigestInt(w hash.Hash, value int64) {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(value))
	w.Write(buf[:])
}
