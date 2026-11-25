package world

import "strings"

func TextLines(text []byte) ([]string, error) {
	s := string(text)
	if !utf8Valid(s) {
		return nil, errNotUTF8
	}
	lines := strings.Split(s, "\n")
	if strings.HasSuffix(s, "\n") {
		lines = lines[:len(lines)-1]
	}
	return lines, nil
}
func SpliceLines(prior []byte, from, to uint64, replacement []byte) (result1 []byte, result2 error) {
	__ractx := &_racb05120fCtx{v0: prior, v1: from, v2: to, v3: replacement}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		_racb05120fRecoverReturn(value)
	}()
	defer func() {
		_racb05120fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _racb05120fCtx struct {
	v0     []byte
	v1     uint64
	v2     uint64
	v3     []byte
	t4     []byte
	t5     error
	v6     Doc
	v7     error
	v8     []string
	v9     Doc
	defers []func()
}

func (__ractx *_racb05120fCtx) _racb05120fStep1() {
	__ractx.v6, __ractx.v7 = ParseDoc(__ractx.v0)
}
func (__ractx *_racb05120fCtx) _racb05120fCond3() bool {
	return __ractx.v7 != nil
}
func (__ractx *_racb05120fCtx) _racb05120fThen4() {
	{
		__ractx.t4, __ractx.t5 = nil, __ractx.v7
		panic(_racb05120fReturn)
	}
}
func (__ractx *_racb05120fCtx) _racb05120fIf2() {
	if __ractx._racb05120fCond3() {
		__ractx._racb05120fThen4()
	}
}
func (__ractx *_racb05120fCtx) _racb05120fStep5() {
	__ractx.v8, __ractx.v7 = TextLines(__ractx.v3)
}
func (__ractx *_racb05120fCtx) _racb05120fCond7() bool {
	return __ractx.v7 != nil
}
func (__ractx *_racb05120fCtx) _racb05120fThen8() {
	{
		__ractx.t4, __ractx.t5 = nil, __ractx.v7
		panic(_racb05120fReturn)
	}
}
func (__ractx *_racb05120fCtx) _racb05120fIf6() {
	if __ractx._racb05120fCond7() {
		__ractx._racb05120fThen8()
	}
}
func (__ractx *_racb05120fCtx) _racb05120fStep9() {
	__ractx.v9, __ractx.v7 = __ractx.v6.Splice(__ractx.v1, __ractx.v2, __ractx.v8)
}
func (__ractx *_racb05120fCtx) _racb05120fCond11() bool {
	return __ractx.v7 != nil
}
func (__ractx *_racb05120fCtx) _racb05120fThen12() {
	{
		__ractx.t4, __ractx.t5 = nil, __ractx.v7
		panic(_racb05120fReturn)
	}
}
func (__ractx *_racb05120fCtx) _racb05120fIf10() {
	if __ractx._racb05120fCond11() {
		__ractx._racb05120fThen12()
	}
}
