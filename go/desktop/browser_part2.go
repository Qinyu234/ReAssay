package desktop

import (
	"errors"
	"os"
	"path/filepath"
)

func (__ractx *_rab8e24e96Ctx) _rab8e24e96Range8() {
	__ractx._rab8e24e96RangeValue9()
	for _, __ractx.v5 = range __ractx.t10 {
		if _rab8e24e96RunLoop(2, func() {
			__ractx._rab8e24e96Loop10()
		}) {
			return
		}
	}
}
func (__ractx *_rab8e24e96Ctx) execute() {
	__ractx._rab8e24e96Range1()
	__ractx._rab8e24e96Range8()
	{
		__ractx.t0, __ractx.t1 = "", errors.New("desktop: no supported browser found")
		panic(_rab8e24e96Return)
	}
}

var _rab8e24e96Return = &struct{}{}

type _rab8e24e96Loop struct {
	id        int
	breakLoop bool
}

func _rab8e24e96RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab8e24e96RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab8e24e96Return {
		panic(value)
	}
}
func _rab8e24e96RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab8e24e96RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab8e24e96RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab8e24e96Loop)
	if !_rab8e24e96LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab8e24e96LoopMatches(signal _rab8e24e96Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab8e24e96All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab8e24e96Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func browserPaths() []string {
	var candidates []string
	add := func(base string, suffix string) {
		if base != "" {
			candidates = append(candidates, filepath.Join(base, suffix))
		}
	}
	edge := filepath.Join("Microsoft", "Edge", "Application", "msedge.exe")
	chrome := filepath.Join("Google", "Chrome", "Application", "chrome.exe")
	add(os.Getenv("ProgramFiles(x86)"), edge)
	add(os.Getenv("ProgramFiles"), edge)
	add(os.Getenv("LOCALAPPDATA"), edge)
	add(os.Getenv("ProgramFiles(x86)"), chrome)
	add(os.Getenv("ProgramFiles"), chrome)
	add(os.Getenv("LOCALAPPDATA"), chrome)
	return candidates
}
