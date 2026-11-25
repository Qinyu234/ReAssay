package world

import "strings"

func EncodeAnchor(line string, present bool) []byte {
	if !present {
		return nil
	}
	return append([]byte{1}, line...)
}
func DecodeAnchor(bytes []byte) (result1 string, result2 bool, result3 error) {
	__ractx := &_ra5c43ed88Ctx{v0: bytes}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		result3 = __ractx.t3
		_ra5c43ed88RecoverReturn(value)
	}()
	defer func() {
		_ra5c43ed88RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5c43ed88Ctx struct {
	v0     []byte
	t1     string
	t2     bool
	t3     error
	v4     string
	defers []func()
}

func (__ractx *_ra5c43ed88Ctx) _ra5c43ed88Cond2() bool {
	return len(__ractx.v0) == 0
}
func (__ractx *_ra5c43ed88Ctx) _ra5c43ed88Then3() {
	{
		__ractx.t1, __ractx.t2, __ractx.t3 = "", false, nil
		panic(_ra5c43ed88Return)
	}
}
func (__ractx *_ra5c43ed88Ctx) _ra5c43ed88If1() {
	if __ractx._ra5c43ed88Cond2() {
		__ractx._ra5c43ed88Then3()
	}
}
func (__ractx *_ra5c43ed88Ctx) _ra5c43ed88Cond5() bool {
	return __ractx.v0[0] != 1
}
func (__ractx *_ra5c43ed88Ctx) _ra5c43ed88Then6() {
	{
		__ractx.t1, __ractx.t2, __ractx.t3 = "", false, errAnchorMarker
		panic(_ra5c43ed88Return)
	}
}
func (__ractx *_ra5c43ed88Ctx) _ra5c43ed88If4() {
	if __ractx._ra5c43ed88Cond5() {
		__ractx._ra5c43ed88Then6()
	}
}
func (__ractx *_ra5c43ed88Ctx) _ra5c43ed88Step7() {
	__ractx.v4 = string(__ractx.v0[1:])
}
func (__ractx *_ra5c43ed88Ctx) _ra5c43ed88Cond9() bool {
	return !utf8Valid(__ractx.v4)
}
func (__ractx *_ra5c43ed88Ctx) _ra5c43ed88Then10() {
	{
		__ractx.t1, __ractx.t2, __ractx.t3 = "", false, errNotUTF8
		panic(_ra5c43ed88Return)
	}
}
func (__ractx *_ra5c43ed88Ctx) _ra5c43ed88If8() {
	if __ractx._ra5c43ed88Cond9() {
		__ractx._ra5c43ed88Then10()
	}
}
func (__ractx *_ra5c43ed88Ctx) _ra5c43ed88Cond12() bool {
	return strings.Contains(__ractx.v4, "\n")
}
func (__ractx *_ra5c43ed88Ctx) _ra5c43ed88Then13() {
	{
		__ractx.t1, __ractx.t2, __ractx.t3 = "", false, errAnchorOneLine
		panic(_ra5c43ed88Return)
	}
}
func (__ractx *_ra5c43ed88Ctx) _ra5c43ed88If11() {
	if __ractx._ra5c43ed88Cond12() {
		__ractx._ra5c43ed88Then13()
	}
}
