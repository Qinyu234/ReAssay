package bash

func _ra19f67c28All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra19f67c28Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func breaksSegment(kind Kind) bool {
	switch kind {
	case Semi, And, Or, LParen, RParen, LBrace, RBrace:
		return true
	}
	return false
}
func segmentText(runes []rune, from, to int) (result1 string) {
	__ractx := &_rab0780e1Ctx{v0: runes, v1: from, v2: to}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_rab0780e1RecoverReturn(value)
	}()
	defer func() {
		_rab0780e1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab0780e1Ctx struct {
	v0     []rune
	v1     int
	v2     int
	t3     string
	defers []func()
}

func (__ractx *_rab0780e1Ctx) _rab0780e1Cond2() bool {
	return __ractx.v1 < 0
}
func (__ractx *_rab0780e1Ctx) _rab0780e1Step4() {
	__ractx.v1 = 0
}
func (__ractx *_rab0780e1Ctx) _rab0780e1Then3() {
	__ractx._rab0780e1Step4()
}
func (__ractx *_rab0780e1Ctx) _rab0780e1If1() {
	if __ractx._rab0780e1Cond2() {
		__ractx._rab0780e1Then3()
	}
}
func (__ractx *_rab0780e1Ctx) _rab0780e1Cond6() bool {
	return __ractx.v2 > len(__ractx.v0)
}
func (__ractx *_rab0780e1Ctx) _rab0780e1Step8() {
	__ractx.v2 = len(__ractx.v0)
}
func (__ractx *_rab0780e1Ctx) _rab0780e1Then7() {
	__ractx._rab0780e1Step8()
}
func (__ractx *_rab0780e1Ctx) _rab0780e1If5() {
	if __ractx._rab0780e1Cond6() {
		__ractx._rab0780e1Then7()
	}
}
func (__ractx *_rab0780e1Ctx) _rab0780e1Cond10() bool {
	return __ractx.v1 >= __ractx.v2
}
func (__ractx *_rab0780e1Ctx) _rab0780e1Then11() {
	{
		__ractx.t3 = ""
		panic(_rab0780e1Return)
	}
}
func (__ractx *_rab0780e1Ctx) _rab0780e1If9() {
	if __ractx._rab0780e1Cond10() {
		__ractx._rab0780e1Then11()
	}
}
