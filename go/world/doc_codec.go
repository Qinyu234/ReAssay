package world

import "strings"

func EncodeBlock(lines []string) []byte {
	var b strings.Builder
	for _, line := range lines {
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return []byte(b.String())
}
func DecodeBlock(bytes []byte) (result1 []string, result2 error) {
	__ractx := &_ra53b588cdCtx{v0: bytes}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra53b588cdRecoverReturn(value)
	}()
	defer func() {
		_ra53b588cdRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra53b588cdCtx struct {
	v0     []byte
	t1     []string
	t2     error
	v3     string
	v4     []string
	v5     string
	defers []func()
}

func (__ractx *_ra53b588cdCtx) _ra53b588cdCond2() bool {
	return len(__ractx.v0) == 0
}
func (__ractx *_ra53b588cdCtx) _ra53b588cdThen3() {
	{
		__ractx.t1, __ractx.t2 = nil, nil
		panic(_ra53b588cdReturn)
	}
}
func (__ractx *_ra53b588cdCtx) _ra53b588cdIf1() {
	if __ractx._ra53b588cdCond2() {
		__ractx._ra53b588cdThen3()
	}
}
func (__ractx *_ra53b588cdCtx) _ra53b588cdStep4() {
	__ractx.v3 = string(__ractx.v0)
}
func (__ractx *_ra53b588cdCtx) _ra53b588cdCond6() bool {
	return !utf8Valid(__ractx.v3)
}
func (__ractx *_ra53b588cdCtx) _ra53b588cdThen7() {
	{
		__ractx.t1, __ractx.t2 = nil, errNotUTF8
		panic(_ra53b588cdReturn)
	}
}
func (__ractx *_ra53b588cdCtx) _ra53b588cdIf5() {
	if __ractx._ra53b588cdCond6() {
		__ractx._ra53b588cdThen7()
	}
}
func (__ractx *_ra53b588cdCtx) _ra53b588cdStep8() {
	__ractx.v4 = strings.Split(__ractx.v3, "\n")
	__ractx.v5 = __ractx.v4[len(__ractx.v4)-1]
	__ractx.v4 = __ractx.v4[:len(__ractx.v4)-1]
}
func (__ractx *_ra53b588cdCtx) _ra53b588cdCond10() bool {
	return __ractx.v5 != ""
}
func (__ractx *_ra53b588cdCtx) _ra53b588cdThen11() {
	{
		__ractx.t1, __ractx.t2 = nil, errBlockNewline
		panic(_ra53b588cdReturn)
	}
}
func (__ractx *_ra53b588cdCtx) _ra53b588cdIf9() {
	if __ractx._ra53b588cdCond10() {
		__ractx._ra53b588cdThen11()
	}
}
func (__ractx *_ra53b588cdCtx) execute() {
	__ractx._ra53b588cdIf1()
	__ractx._ra53b588cdStep4()
	__ractx._ra53b588cdIf5()
	__ractx._ra53b588cdStep8()
	__ractx._ra53b588cdIf9()
	{
		__ractx.t1, __ractx.t2 = __ractx.v4, nil
		panic(_ra53b588cdReturn)
	}
}

var _ra53b588cdReturn = &struct{}{}
