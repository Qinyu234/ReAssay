package world

import "strings"

type Doc struct {
	Lines           []string
	TrailingNewline bool
}

func ParseDoc(prior []byte) (result1 Doc, result2 error) {
	__ractx := &_ra623b2239Ctx{v0: prior}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra623b2239RecoverReturn(value)
	}()
	defer func() {
		_ra623b2239RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra623b2239Ctx struct {
	v0     []byte
	t1     Doc
	t2     error
	v3     string
	v4     bool
	v5     []string
	defers []func()
}

func (__ractx *_ra623b2239Ctx) _ra623b2239Step1() {
	__ractx.v3 = string(__ractx.v0)
}
func (__ractx *_ra623b2239Ctx) _ra623b2239Cond3() bool {
	return !utf8Valid(__ractx.v3)
}
func (__ractx *_ra623b2239Ctx) _ra623b2239Then4() {
	{
		__ractx.t1, __ractx.t2 = Doc{}, errNotUTF8
		panic(_ra623b2239Return)
	}
}
func (__ractx *_ra623b2239Ctx) _ra623b2239If2() {
	if __ractx._ra623b2239Cond3() {
		__ractx._ra623b2239Then4()
	}
}
func (__ractx *_ra623b2239Ctx) _ra623b2239Cond6() bool {
	return __ractx.v3 == ""
}
func (__ractx *_ra623b2239Ctx) _ra623b2239Then7() {
	{
		__ractx.t1, __ractx.t2 = Doc{Lines: nil, TrailingNewline: true}, nil
		panic(_ra623b2239Return)
	}
}
func (__ractx *_ra623b2239Ctx) _ra623b2239If5() {
	if __ractx._ra623b2239Cond6() {
		__ractx._ra623b2239Then7()
	}
}
func (__ractx *_ra623b2239Ctx) _ra623b2239Step8() {
	__ractx.v4 = strings.HasSuffix(__ractx.v3, "\n")
	__ractx.v5 = strings.Split(__ractx.v3, "\n")
}
func (__ractx *_ra623b2239Ctx) _ra623b2239Cond10() bool {
	return __ractx.v4
}
func (__ractx *_ra623b2239Ctx) _ra623b2239Step12() {
	__ractx.v5 = __ractx.v5[:len(__ractx.v5)-1]
}
func (__ractx *_ra623b2239Ctx) _ra623b2239Then11() {
	__ractx._ra623b2239Step12()
}
func (__ractx *_ra623b2239Ctx) _ra623b2239If9() {
	if __ractx._ra623b2239Cond10() {
		__ractx._ra623b2239Then11()
	}
}
func (__ractx *_ra623b2239Ctx) execute() {
	__ractx._ra623b2239Step1()
	__ractx._ra623b2239If2()
	__ractx._ra623b2239If5()
	__ractx._ra623b2239Step8()
	__ractx._ra623b2239If9()
	{
		__ractx.t1, __ractx.t2 = Doc{Lines: __ractx.v5, TrailingNewline: __ractx.v4}, nil
		panic(_ra623b2239Return)
	}
}

var _ra623b2239Return = &struct{}{}
