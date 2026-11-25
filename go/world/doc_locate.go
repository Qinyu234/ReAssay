package world

func locateBlock(doc Doc, post, anchor []byte, hint uint64) (result1 int, result2 error) {
	__ractx := &_racb3d45d8Ctx{v0: doc, v1: post, v2: anchor, v3: hint}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		_racb3d45d8RecoverReturn(value)
	}()
	defer func() {
		_racb3d45d8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _racb3d45d8Ctx struct {
	v0     Doc
	v1     []byte
	v2     []byte
	v3     uint64
	t4     int
	t5     error
	v6     []string
	v7     error
	v8     []int
	v9     int
	v10    string
	v11    bool
	v12    []int
	v13    int
	v14    string
	v15    []int
	v16    int
	defers []func()
	t18    []string
	t19    []int
}

func (__ractx *_racb3d45d8Ctx) _racb3d45d8Step1() {
	__ractx.v6, __ractx.v7 = DecodeBlock(__ractx.v1)
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Cond3() bool {
	return __ractx.v7 != nil
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Then4() {
	{
		__ractx.t4, __ractx.t5 = 0, __ractx.v7
		panic(_racb3d45d8Return)
	}
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8If2() {
	if __ractx._racb3d45d8Cond3() {
		__ractx._racb3d45d8Then4()
	}
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Cond6() bool {
	return len(__ractx.v6) > 0
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Cond9() bool {
	return len(__ractx.v0.Lines) >= len(__ractx.v6)
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Init12() {
	__ractx.v9 = 0
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Cond13() bool {
	return __ractx.v9 <= len(__ractx.v0.Lines)-len(__ractx.v6)
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Cond16() bool {
	return equalLines(__ractx.v0.Lines[__ractx.v9:__ractx.v9+len(__ractx.v6)], __ractx.v6)
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Step18() {
	__ractx.v8 = append(__ractx.v8, __ractx.v9)
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Then17() {
	__ractx._racb3d45d8Step18()
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8If15() {
	if __ractx._racb3d45d8Cond16() {
		__ractx._racb3d45d8Then17()
	}
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Loop14() {
	__ractx._racb3d45d8If15()
}
func (__ractx *_racb3d45d8Ctx) _racb3d45d8Post19() {
	__ractx.v9++
}
