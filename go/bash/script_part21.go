package bash

func _raef701ec4LoopMatches(signal _raef701ec4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raef701ec4All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raef701ec4Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func tokenName(kind Kind) (result1 string) {
	__ractx := &_raf8b42cfaCtx{v0: kind}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raf8b42cfaRecoverReturn(value)
	}()
	defer func() {
		_raf8b42cfaRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf8b42cfaCtx struct {
	v0     Kind
	t1     string
	defers []func()
	t3     Kind
}

func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase2() bool {
	return __ractx.t3 == Word
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCaseBody3() {
	{
		__ractx.t1 = "word"
		panic(_raf8b42cfaReturn)
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase4() bool {
	return __ractx.t3 == Redirect
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCaseBody5() {
	{
		__ractx.t1 = ">"
		panic(_raf8b42cfaReturn)
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase6() bool {
	return __ractx.t3 == RedirectAppend
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCaseBody7() {
	{
		__ractx.t1 = ">>"
		panic(_raf8b42cfaReturn)
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase8() bool {
	return __ractx.t3 == Pipe
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCaseBody9() {
	{
		__ractx.t1 = "|"
		panic(_raf8b42cfaReturn)
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase10() bool {
	return __ractx.t3 == And
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCaseBody11() {
	{
		__ractx.t1 = "&&"
		panic(_raf8b42cfaReturn)
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase12() bool {
	return __ractx.t3 == Or
}
