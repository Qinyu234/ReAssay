package bash

import (
	"reassay/world"
	"strings"
)

type hiddenPathError struct {
	err  error
	root string
}

func (e hiddenPathError) Error() string {
	text := e.err.Error()
	text = strings.ReplaceAll(text, e.root+`\`, "")
	text = strings.ReplaceAll(text, e.root+"/", "")
	text = strings.ReplaceAll(text, e.root, "")
	return strings.ReplaceAll(text, `\`, "/")
}
func (e hiddenPathError) Unwrap() error {
	return e.err
}
func HideHostRootWorld(w *world.World, err error) error {
	if w == nil {
		return err
	}
	return HideHostRoot(err, w.Root())
}
func HideHostRootText(w *world.World, mount Mount, text string) (result1 string) {
	__ractx := &_raa4ae47c2Ctx{v0: w, v1: mount, v2: text}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_raa4ae47c2RecoverReturn(value)
	}()
	defer func() {
		_raa4ae47c2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa4ae47c2Ctx struct {
	v0     *world.World
	v1     Mount
	v2     string
	t3     string
	defers []func()
}

func (__ractx *_raa4ae47c2Ctx) _raa4ae47c2Cond2() bool {
	return _raAny(func() bool {
		return __ractx.v0 == nil
	}, func() bool {
		return __ractx.v2 == ""
	}, func() bool {
		return !__ractx.v1.Valid()
	})
}
func (__ractx *_raa4ae47c2Ctx) _raa4ae47c2Then3() {
	{
		__ractx.t3 = __ractx.v2
		panic(_raa4ae47c2Return)
	}
}
func (__ractx *_raa4ae47c2Ctx) _raa4ae47c2If1() {
	if __ractx._raa4ae47c2Cond2() {
		__ractx._raa4ae47c2Then3()
	}
}
func (__ractx *_raa4ae47c2Ctx) execute() {
	__ractx._raa4ae47c2If1()
	{
		__ractx.t3 = replaceHostRoot(__ractx.v2, __ractx.v0.Root(), __ractx.v1.Path())
		panic(_raa4ae47c2Return)
	}
}

var _raa4ae47c2Return = &struct{}{}

type _raa4ae47c2Loop struct {
	id        int
	breakLoop bool
}

func _raa4ae47c2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa4ae47c2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa4ae47c2Return {
		panic(value)
	}
}
func _raa4ae47c2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa4ae47c2RecoverLoop(id, recover())
	}()
	fn()
	return
}
