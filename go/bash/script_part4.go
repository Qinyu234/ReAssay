package bash

import "strings"

func _ra1221e187RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1221e187RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1221e187RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1221e187Loop)
	if !_ra1221e187LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1221e187LoopMatches(signal _ra1221e187Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1221e187All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1221e187Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}

type Script struct{ Atoms []Atom }

func ParseScript(text string) (result1 *Script, result2 error) {
	__ractx := &_ra5f7330eeCtx{v0: text}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra5f7330eeRecoverReturn(value)
	}()
	defer func() {
		_ra5f7330eeRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5f7330eeCtx struct {
	v0     string
	t1     *Script
	t2     error
	v3     *Script
	v4     *scriptState
	v5     string
	v6     string
	v7     []Token
	v8     error
	v9     error
	v10    []Atom
	defers []func()
	t12    []string
}

func (__ractx *_ra5f7330eeCtx) _ra5f7330eeStep1() {
	__ractx.v3 = &Script{}
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeStep2() {
	__ractx.v4 = &scriptState{}
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeRangeValue4() {
	__ractx.t12 = strings.Split(__ractx.v0, "\n")
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeStep6() {
	__ractx.v6 = strings.TrimSpace(__ractx.v5)
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeCond8() bool {
	return __ractx.v6 == "" || strings.HasPrefix(__ractx.v6, "#")
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeThen9() {
	panic(_ra5f7330eeLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeIf7() {
	if __ractx._ra5f7330eeCond8() {
		__ractx._ra5f7330eeThen9()
	}
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeStep10() {
	__ractx.v7, __ractx.v8 = Split(__ractx.v6)
}
