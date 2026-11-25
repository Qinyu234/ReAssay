package kernel

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"reassay/world"
)

func Digest(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}
func (k *K) readMaybe(path string) (result1 []byte, result2 bool, result3 error) {
	__ractx := &_rac75f6485Ctx{v0: k, v1: path}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		result3 = __ractx.t4
		_rac75f6485RecoverReturn(value)
	}()
	defer func() {
		_rac75f6485RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rac75f6485Ctx struct {
	v0     *K
	v1     string
	t2     []byte
	t3     bool
	t4     error
	v5     []byte
	v6     error
	defers []func()
}

func (__ractx *_rac75f6485Ctx) _rac75f6485Step1() {
	__ractx.v5, __ractx.v6 = __ractx.v0.world.ReadBytes(__ractx.v1)
}
func (__ractx *_rac75f6485Ctx) _rac75f6485Cond3() bool {
	return __ractx.v6 == nil
}
func (__ractx *_rac75f6485Ctx) _rac75f6485Then4() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = __ractx.v5, true, nil
		panic(_rac75f6485Return)
	}
}
func (__ractx *_rac75f6485Ctx) _rac75f6485If2() {
	if __ractx._rac75f6485Cond3() {
		__ractx._rac75f6485Then4()
	}
}
func (__ractx *_rac75f6485Ctx) _rac75f6485Cond6() bool {
	return errors.Is(__ractx.v6, fs.ErrNotExist) || errors.Is(__ractx.v6, world.ErrNotVisible)
}
func (__ractx *_rac75f6485Ctx) _rac75f6485Then7() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, false, nil
		panic(_rac75f6485Return)
	}
}
func (__ractx *_rac75f6485Ctx) _rac75f6485If5() {
	if __ractx._rac75f6485Cond6() {
		__ractx._rac75f6485Then7()
	}
}
func (__ractx *_rac75f6485Ctx) execute() {
	__ractx._rac75f6485Step1()
	__ractx._rac75f6485If2()
	__ractx._rac75f6485If5()
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, false, fmt.Errorf("read %s: %w", __ractx.v1, __ractx.v6)
		panic(_rac75f6485Return)
	}
}

var _rac75f6485Return = &struct{}{}

type _rac75f6485Loop struct {
	id        int
	breakLoop bool
}

func _rac75f6485RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac75f6485RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac75f6485Return {
		panic(value)
	}
}
