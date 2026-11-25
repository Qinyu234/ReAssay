package main

import (
	"reassay/store"
	"strings"
)

func _ra245246c7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra245246c7RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra245246c7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra245246c7Loop)
	if !_ra245246c7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra245246c7LoopMatches(signal _ra245246c7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra245246c7All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra245246c7Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func aside(ev store.Event, arrow string) (string, bool) {
	switch ev.Type {
	case "todo":
		return arrow + " todo:\n" + indent(store.RenderTodo(ev.Items), "  "), true
	case "notice":
		return arrow + " notice: " + ev.Content + "\n", true
	}
	return "", false
}
func indent(text, prefix string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	for index, line := range lines {
		if line != "" {
			lines[index] = prefix + line
		}
	}
	return strings.Join(lines, "\n") + "\n"
}
func fsNote(ev store.Event) (result1 string) {
	__ractx := &_ra935f274Ctx{v0: ev}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra935f274RecoverReturn(value)
	}()
	defer func() {
		_ra935f274RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra935f274Ctx struct {
	v0     store.Event
	t1     string
	v2     []string
	v3     []string
	v4     store.AtomRef
	defers []func()
	t6     []store.AtomRef
}

func (__ractx *_ra935f274Ctx) _ra935f274Cond2() bool {
	return __ractx.v0.FsGroup != ""
}
func (__ractx *_ra935f274Ctx) _ra935f274Step4() {
	__ractx.v2 = append(__ractx.v2, "group "+__ractx.v0.FsGroup)
}
func (__ractx *_ra935f274Ctx) _ra935f274Then3() {
	__ractx._ra935f274Step4()
}
func (__ractx *_ra935f274Ctx) _ra935f274If1() {
	if __ractx._ra935f274Cond2() {
		__ractx._ra935f274Then3()
	}
}
func (__ractx *_ra935f274Ctx) _ra935f274Cond6() bool {
	return len(__ractx.v0.FsAtoms) > 0
}
