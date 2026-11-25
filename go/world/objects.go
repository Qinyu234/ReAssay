package world

import (
	"os"
	"path/filepath"

	"github.com/klauspost/compress/zstd"
)

const maxBlobRawBytes = 1 << 30

type objectStore struct{ root string }

func openObjects(stateRoot string) *objectStore {
	return &objectStore{root: filepath.Join(stateRoot, "objects")}
}
func (s *objectStore) put(raw []byte) (result1 string, result2 error) {
	__ractx := &_ra5df41ef8Ctx{v0: s, v1: raw}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra5df41ef8RecoverReturn(value)
	}()
	defer func() {
		_ra5df41ef8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5df41ef8Ctx struct {
	v0     *objectStore
	v1     []byte
	t2     string
	t3     error
	v4     string
	v5     string
	v6     error
	v7     []byte
	v8     *zstd.Encoder
	v9     error
	v10    []byte
	v11    string
	v12    error
	v13    *os.File
	v14    string
	v15    error
	v16    error
	v17    error
	v18    error
	defers []func()
}

func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Step1() {
	__ractx.v4 = digestOf(__ractx.v1)
	__ractx.v5 = __ractx.v0.blobPath(__ractx.v4)
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Cond3() bool {
	return __ractx.v6 == nil
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8IfInit4() {
	_, __ractx.v6 = os.Stat(__ractx.v5)
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Then5() {
	{
		__ractx.t2, __ractx.t3 = __ractx.v4, nil
		panic(_ra5df41ef8Return)
	}
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8If2() {
	__ractx._ra5df41ef8IfInit4()
	if __ractx._ra5df41ef8Cond3() {
		__ractx._ra5df41ef8Then5()
	}
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Step6() {
	__ractx.v7 = __ractx.v1
	__ractx.v8, __ractx.v9 = blobEncoder()
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Cond8() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Then9() {
	{
		__ractx.t2, __ractx.t3 = "", __ractx.v9
		panic(_ra5df41ef8Return)
	}
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8If7() {
	if __ractx._ra5df41ef8Cond8() {
		__ractx._ra5df41ef8Then9()
	}
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Step10() {
	__ractx.v10 = __ractx.v8.EncodeAll(__ractx.v1, nil)
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Cond12() bool {
	return len(__ractx.v10) < len(__ractx.v1) || hasZstdMagic(__ractx.v1)
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Step14() {
	__ractx.v7 = __ractx.v10
}
