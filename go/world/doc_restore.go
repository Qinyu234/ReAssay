package world

func restoreBlock(doc Doc, pre, post, anchor []byte, hint uint64) (result1 Doc, result2 error) {
	__ractx := &_ra2357a107Ctx{v0: doc, v1: pre, v2: post, v3: anchor, v4: hint}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		result2 = __ractx.t6
		_ra2357a107RecoverReturn(value)
	}()
	defer func() {
		_ra2357a107RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra2357a107Ctx struct {
	v0     Doc
	v1     []byte
	v2     []byte
	v3     []byte
	v4     uint64
	t5     Doc
	t6     error
	v7     int
	v8     error
	v9     []string
	v10    []string
	defers []func()
}

func (__ractx *_ra2357a107Ctx) _ra2357a107Step1() {
	__ractx.v7, __ractx.v8 = locateBlock(__ractx.v0, __ractx.v2, __ractx.v3, __ractx.v4)
}
func (__ractx *_ra2357a107Ctx) _ra2357a107Cond3() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra2357a107Ctx) _ra2357a107Then4() {
	{
		__ractx.t5, __ractx.t6 = Doc{}, __ractx.v8
		panic(_ra2357a107Return)
	}
}
func (__ractx *_ra2357a107Ctx) _ra2357a107If2() {
	if __ractx._ra2357a107Cond3() {
		__ractx._ra2357a107Then4()
	}
}
func (__ractx *_ra2357a107Ctx) _ra2357a107Step5() {
	__ractx.v9, __ractx.v8 = DecodeBlock(__ractx.v1)
}
func (__ractx *_ra2357a107Ctx) _ra2357a107Cond7() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra2357a107Ctx) _ra2357a107Then8() {
	{
		__ractx.t5, __ractx.t6 = Doc{}, __ractx.v8
		panic(_ra2357a107Return)
	}
}
func (__ractx *_ra2357a107Ctx) _ra2357a107If6() {
	if __ractx._ra2357a107Cond7() {
		__ractx._ra2357a107Then8()
	}
}
func (__ractx *_ra2357a107Ctx) _ra2357a107Step9() {
	__ractx.v10, __ractx.v8 = DecodeBlock(__ractx.v2)
}
func (__ractx *_ra2357a107Ctx) _ra2357a107Cond11() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra2357a107Ctx) _ra2357a107Then12() {
	{
		__ractx.t5, __ractx.t6 = Doc{}, __ractx.v8
		panic(_ra2357a107Return)
	}
}
func (__ractx *_ra2357a107Ctx) _ra2357a107If10() {
	if __ractx._ra2357a107Cond11() {
		__ractx._ra2357a107Then12()
	}
}
func (__ractx *_ra2357a107Ctx) _ra2357a107Cond14() bool {
	return len(__ractx.v10) == 0
}
func (__ractx *_ra2357a107Ctx) _ra2357a107Then15() {
	{
		__ractx.t5, __ractx.t6 = __ractx.v0.Insert(uint64(__ractx.v7), __ractx.v9)
		panic(_ra2357a107Return)
	}
}
