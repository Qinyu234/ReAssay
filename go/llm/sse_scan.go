package llm

import "bytes"

func scanSSELines(data []byte, atEOF bool) (advance int, token []byte, err error) {
	__ractx := &_rac9e8c077Ctx{v0: data, v1: atEOF}
	defer func() {
		value := recover()
		advance = __ractx.v2
		token = __ractx.v3
		err = __ractx.v4
		_rac9e8c077RecoverReturn(value)
	}()
	defer func() {
		_rac9e8c077RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rac9e8c077Ctx struct {
	v0     []byte
	v1     bool
	v2     int
	v3     []byte
	v4     error
	v5     int
	v6     int
	defers []func()
}

func (__ractx *_rac9e8c077Ctx) _rac9e8c077Cond2() bool {
	return __ractx.v5 >= 0
}
func (__ractx *_rac9e8c077Ctx) _rac9e8c077IfInit3() {
	__ractx.v5 = bytes.IndexAny(__ractx.v0, "\r\n")
}
func (__ractx *_rac9e8c077Ctx) _rac9e8c077Cond6() bool {
	return _raAll(func() bool {
		return __ractx.v0[__ractx.v5] == '\r'
	}, func() bool {
		return __ractx.v5+1 == len(__ractx.v0)
	}, func() bool {
		return !__ractx.v1
	})
}
func (__ractx *_rac9e8c077Ctx) _rac9e8c077Then7() {
	{
		__ractx.v2, __ractx.v3, __ractx.v4 = 0, nil, nil
		panic(_rac9e8c077Return)
	}
}
func (__ractx *_rac9e8c077Ctx) _rac9e8c077If5() {
	if __ractx._rac9e8c077Cond6() {
		__ractx._rac9e8c077Then7()
	}
}
func (__ractx *_rac9e8c077Ctx) _rac9e8c077Step8() {
	__ractx.v6 = __ractx.v5 + 1
}
func (__ractx *_rac9e8c077Ctx) _rac9e8c077Cond10() bool {
	return _raAll(func() bool {
		return __ractx.v0[__ractx.v5] == '\r'
	}, func() bool {
		return __ractx.v5+1 < len(__ractx.v0)
	}, func() bool {
		return __ractx.v0[__ractx.v5+1] == '\n'
	})
}
func (__ractx *_rac9e8c077Ctx) _rac9e8c077Step12() {
	__ractx.v6 = __ractx.v5 + 2
}
func (__ractx *_rac9e8c077Ctx) _rac9e8c077Then11() {
	__ractx._rac9e8c077Step12()
}
func (__ractx *_rac9e8c077Ctx) _rac9e8c077If9() {
	if __ractx._rac9e8c077Cond10() {
		__ractx._rac9e8c077Then11()
	}
}
func (__ractx *_rac9e8c077Ctx) _rac9e8c077Then4() {
	__ractx._rac9e8c077If5()
	__ractx._rac9e8c077Step8()
	__ractx._rac9e8c077If9()
	{
		__ractx.v2, __ractx.v3, __ractx.v4 = __ractx.v6, __ractx.v0[:__ractx.v5], nil
		panic(_rac9e8c077Return)
	}
}
func (__ractx *_rac9e8c077Ctx) _rac9e8c077If1() {
	__ractx._rac9e8c077IfInit3()
	if __ractx._rac9e8c077Cond2() {
		__ractx._rac9e8c077Then4()
	}
}
func (__ractx *_rac9e8c077Ctx) _rac9e8c077Cond14() bool {
	return __ractx.v1 && len(__ractx.v0) > 0
}
func (__ractx *_rac9e8c077Ctx) _rac9e8c077Then15() {
	{
		__ractx.v2, __ractx.v3, __ractx.v4 = len(__ractx.v0), __ractx.v0, nil
		panic(_rac9e8c077Return)
	}
}
func (__ractx *_rac9e8c077Ctx) _rac9e8c077If13() {
	if __ractx._rac9e8c077Cond14() {
		__ractx._rac9e8c077Then15()
	}
}
