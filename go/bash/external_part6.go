package bash

import (
	"fmt"
	"strings"
)

func (__ractx *_ra59d10e7cCtx) _ra59d10e7cRange19() {
	__ractx._ra59d10e7cRangeValue20()
	for _, __ractx.v8 = range __ractx.t11 {
		if _ra59d10e7cRunLoop(2, func() {
			__ractx._ra59d10e7cLoop21()
		}) {
			return
		}
	}
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cStep26() {
	__ractx.v4.WriteString("\nRecovery: ")
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cCond28() bool {
	return __ractx.v7
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cStep30() {
	__ractx.v4.WriteString("chain.jsonl itself has changed or is gone; do not run any mo" +
		"re undo on this project. First restore .reassay/ from versio" +
		"n control or a backup, verify that the chain tail's seq/cmd " +
		"match the last operation you remember, and only then continu" + "e.")
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cThen29() {
	__ractx._ra59d10e7cStep30()
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cIf27() {
	if __ractx._ra59d10e7cCond28() {
		__ractx._ra59d10e7cThen29()
		return
	} else {
		__ractx._ra59d10e7cElse31()
	}
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cStep32() {
	__ractx.v4.WriteString("chain.jsonl is not listed above, so the chain itself may sti" +
		"ll be intact: first copy the whole .reassay/ outside the pro" +
		"ject as evidence, and check whether the chain tail's recorde" +
		"d seq/cmd match the last operation you remember. If they mat" +
		"ch, undo from the tail one record at a time and verify each " +
		"result; if not, trust the .reassay/ from version control or " + "the backup.")
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cElse31() {
	__ractx._ra59d10e7cStep32()
}
func (__ractx *_ra59d10e7cCtx) execute() {
	__ractx._ra59d10e7cStep1()
	{
		__ractx.v4 = *new(strings.Builder)
	}
	__ractx._ra59d10e7cStep2()
	__ractx._ra59d10e7cIf3()
	__ractx._ra59d10e7cStep17()
	__ractx._ra59d10e7cStep18()
	__ractx._ra59d10e7cRange19()
	__ractx._ra59d10e7cStep26()
	__ractx._ra59d10e7cIf27()
	{
		__ractx.t2 = fmt.Errorf("%w\n\n%s", ErrWorldMayBeDirty, __ractx.v4.String())
		panic(_ra59d10e7cReturn)
	}
}

var _ra59d10e7cReturn = &struct{}{}

type _ra59d10e7cLoop struct {
	id        int
	breakLoop bool
}

func _ra59d10e7cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra59d10e7cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra59d10e7cReturn {
		panic(value)
	}
}
func _ra59d10e7cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra59d10e7cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra59d10e7cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra59d10e7cLoop)
	if !_ra59d10e7cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra59d10e7cLoopMatches(signal _ra59d10e7cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
