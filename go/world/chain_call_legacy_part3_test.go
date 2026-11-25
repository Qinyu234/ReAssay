package world

import "bytes"

func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Then39() {
	__ractx._ra2f6bd25Step40()
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25If37() {
	if __ractx._ra2f6bd25Cond38() {
		__ractx._ra2f6bd25Then39()
	}
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Cond42() bool {
	return bytes.Contains([]byte(__ractx.v10[0]), []byte(`"call"`))
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Step44() {
	__ractx.v0.Fatalf("Append wrote a legacy-format record containing the call key: %s", __ractx.v10[0])
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Then43() {
	__ractx._ra2f6bd25Step44()
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25If41() {
	if __ractx._ra2f6bd25Cond42() {
		__ractx._ra2f6bd25Then43()
	}
}
func (__ractx *_ra2f6bd25Ctx) execute() {
	__ractx._ra2f6bd25Step1()
	__ractx._ra2f6bd25If2()
	__ractx._ra2f6bd25Step6()
	__ractx._ra2f6bd25If7()
	__ractx._ra2f6bd25If11()
	__ractx._ra2f6bd25Step15()
	__ractx._ra2f6bd25If16()
	__ractx._ra2f6bd25Step20()
	__ractx._ra2f6bd25If21()
	__ractx._ra2f6bd25Step25()
	__ractx._ra2f6bd25Step26()
	__ractx._ra2f6bd25If27()
	__ractx._ra2f6bd25If31()
	__ractx._ra2f6bd25Step36()
	__ractx._ra2f6bd25If37()
	__ractx._ra2f6bd25If41()
}

var _ra2f6bd25Return = &struct{}{}

type _ra2f6bd25Loop struct {
	id        int
	breakLoop bool
}

func _ra2f6bd25RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2f6bd25RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2f6bd25Return {
		panic(value)
	}
}
func _ra2f6bd25RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2f6bd25RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2f6bd25RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2f6bd25Loop)
	if !_ra2f6bd25LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2f6bd25LoopMatches(signal _ra2f6bd25Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2f6bd25All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
