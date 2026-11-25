package world

import "os"

func (s *objectStore) get(digest string) (result1 []byte, result2 bool, result3 error) {
	__ractx := &_ra26d69d85Ctx{v0: s, v1: digest}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		result3 = __ractx.t4
		_ra26d69d85RecoverReturn(value)
	}()
	defer func() {
		_ra26d69d85RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra26d69d85Ctx struct {
	v0     *objectStore
	v1     string
	t2     []byte
	t3     bool
	t4     error
	v5     []byte
	v6     error
	v7     []byte
	v8     error
	defers []func()
}

func (__ractx *_ra26d69d85Ctx) _ra26d69d85Cond2() bool {
	return !isDigest(__ractx.v1)
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85Then3() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, false, nil
		panic(_ra26d69d85Return)
	}
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85If1() {
	if __ractx._ra26d69d85Cond2() {
		__ractx._ra26d69d85Then3()
	}
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85Step4() {
	__ractx.v5, __ractx.v6 = os.ReadFile(__ractx.v0.blobPath(__ractx.v1))
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85Cond6() bool {
	return os.IsNotExist(__ractx.v6)
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85Then7() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, false, ErrNoBlob{Digest: __ractx.v1}
		panic(_ra26d69d85Return)
	}
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85If5() {
	if __ractx._ra26d69d85Cond6() {
		__ractx._ra26d69d85Then7()
	}
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85Cond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85Then10() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, false, __ractx.v6
		panic(_ra26d69d85Return)
	}
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85If8() {
	if __ractx._ra26d69d85Cond9() {
		__ractx._ra26d69d85Then10()
	}
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85Cond12() bool {
	return hasZstdMagic(__ractx.v5)
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85Cond15() bool {
	return __ractx.v8 == nil && digestEqual(__ractx.v7, __ractx.v1)
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85IfInit16() {
	__ractx.v7, __ractx.v8 = decodeBlob(__ractx.v5)
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85Then17() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = __ractx.v7, true, nil
		panic(_ra26d69d85Return)
	}
}
