package bash

import "strings"

func (__ractx *_ra32b20044Ctx) _ra32b20044Then16() {
	{
		__ractx.t1, __ractx.t2 = sedOp{}, errSedFlag
		panic(_ra32b20044Return)
	}
}
func (__ractx *_ra32b20044Ctx) _ra32b20044If14() {
	if __ractx._ra32b20044Cond15() {
		__ractx._ra32b20044Then16()
	}
}
func (__ractx *_ra32b20044Ctx) execute() {
	__ractx._ra32b20044If1()
	__ractx._ra32b20044Step4()
	__ractx._ra32b20044Step5()
	__ractx._ra32b20044If6()
	__ractx._ra32b20044Step9()
	__ractx._ra32b20044If10()
	__ractx._ra32b20044If14()
	{
		__ractx.t1, __ractx.t2 = sedOp{kind: sedSubst,
			pattern: __ractx.v5[0], replacement: __ractx.v5[1], global: __ractx.v6 == "g"}, nil
		panic(_ra32b20044Return)
	}
}

var _ra32b20044Return = &struct{}{}

type _ra32b20044Loop struct {
	id        int
	breakLoop bool
}

func _ra32b20044RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra32b20044RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra32b20044Return {
		panic(value)
	}
}
func _ra32b20044RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra32b20044RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra32b20044RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra32b20044Loop)
	if !_ra32b20044LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra32b20044LoopMatches(signal _ra32b20044Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra32b20044All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra32b20044Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func sedText(text string) string {
	text = strings.TrimPrefix(text, `\`)
	return strings.TrimLeft(text, " \t")
}
func firstRune(text string) (string, int) {
	for _, r := range text {
		return string(r), len(string(r))
	}
	return "", 0
}
