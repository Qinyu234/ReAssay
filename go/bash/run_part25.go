package bash

import "strings"

func (__ractx *_rae17e759fCtx) _rae17e759fThen33() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", nil, nil
		panic(_rae17e759fReturn)
	}
}
func (__ractx *_rae17e759fCtx) _rae17e759fIf31() {
	if __ractx._rae17e759fCond32() {
		__ractx._rae17e759fThen33()
	}
}
func (__ractx *_rae17e759fCtx) execute() {
	__ractx._rae17e759fStep1()
	__ractx._rae17e759fIf2()
	{
		__ractx.v9 = *new([]string)
	}
	__ractx._rae17e759fRange5()
	__ractx._rae17e759fIf31()
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = strings.Join(__ractx.v9, "\n")+"\n", nil, nil
		panic(_rae17e759fReturn)
	}
}

var _rae17e759fReturn = &struct{}{}

type _rae17e759fLoop struct {
	id        int
	breakLoop bool
}

func _rae17e759fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae17e759fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae17e759fReturn {
		panic(value)
	}
}
func _rae17e759fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae17e759fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae17e759fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae17e759fLoop)
	if !_rae17e759fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae17e759fLoopMatches(signal _rae17e759fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae17e759fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae17e759fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func lineMatches(line, needle string, opts grepOpts) bool {
	match := strings.Contains(line, needle)
	if opts.ignoreCase {
		match = strings.Contains(strings.ToLower(line), strings.ToLower(needle))
	}
	if opts.invert {
		return !match
	}
	return match
}
