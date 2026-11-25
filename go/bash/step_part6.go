package bash

import "errors"

func _raa6156026LoopMatches(signal _raa6156026Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa6156026All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa6156026Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func hasPipe(tokens []Token) bool {
	for _, token := range tokens {
		if token.Kind == Pipe {
			return true
		}
	}
	return false
}
func redirectable(kind stepKind) bool {
	switch kind {
	case stepEcho, stepCat, stepHead, stepWc, stepGrep, stepDiff, stepPipe:
		return true
	}
	return false
}
func words(tokens []Token) ([]string, error) {
	out := make([]string, 0, len(tokens))
	for _, token := range tokens {
		if token.Kind != Word {
			return nil, errors.New("redirect needs a stdout command")
		}
		out = append(out, token.Text)
	}
	return out, nil
}
func parseAction(tokens []Token) (result1 *step, result2 error) {
	__ractx := &_rabcf11a6dCtx{v0: tokens}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_rabcf11a6dRecoverReturn(value)
	}()
	defer func() {
		_rabcf11a6dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rabcf11a6dCtx struct {
	v0     []Token
	t1     *step
	t2     error
	v3     []string
	v4     error
	v5     string
	v6     []string
	defers []func()
	t8     string
}

func (__ractx *_rabcf11a6dCtx) _rabcf11a6dStep1() {
	__ractx.v3, __ractx.v4 = words(__ractx.v0)
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dThen4() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_rabcf11a6dReturn)
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dIf2() {
	if __ractx._rabcf11a6dCond3() {
		__ractx._rabcf11a6dThen4()
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCond6() bool {
	return len(__ractx.v3) == 0
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dThen7() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("unknown intercepted command")
		panic(_rabcf11a6dReturn)
	}
}
