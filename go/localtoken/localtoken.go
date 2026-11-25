package localtoken

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func Ensure(root string) (result1 string, result2 error) {
	__ractx := &_ra9f6e75c0Ctx{v0: root}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra9f6e75c0RecoverReturn(value)
	}()
	defer func() {
		_ra9f6e75c0RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra9f6e75c0Ctx struct {
	v0     string
	t1     string
	t2     error
	v3     string
	v4     []byte
	v5     error
	v6     string
	v7     [32]byte
	v8     error
	v9     string
	v10    error
	defers []func()
}

func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0Step1() {
	__ractx.v3 = filepath.Join(__ractx.v0, "token")
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0Cond3() bool {
	return __ractx.v5 == nil
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0IfInit4() {
	__ractx.v4, __ractx.v5 = os.ReadFile(__ractx.v3)
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0Cond7() bool {
	return __ractx.v6 != ""
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0IfInit8() {
	__ractx.v6 = strings.TrimSpace(string(__ractx.v4))
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0Then9() {
	{
		__ractx.t1, __ractx.t2 = __ractx.v6, nil
		panic(_ra9f6e75c0Return)
	}
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0If6() {
	__ractx._ra9f6e75c0IfInit8()
	if __ractx._ra9f6e75c0Cond7() {
		__ractx._ra9f6e75c0Then9()
	}
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0Then5() {
	__ractx._ra9f6e75c0If6()
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0If2() {
	__ractx._ra9f6e75c0IfInit4()
	if __ractx._ra9f6e75c0Cond3() {
		__ractx._ra9f6e75c0Then5()
		return
	} else {
		__ractx._ra9f6e75c0Else10()
	}
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0Cond12() bool {
	return !os.IsNotExist(__ractx.v5)
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0Then13() {
	{
		__ractx.t1, __ractx.t2 = "", fmt.Errorf("failed to read token %s: %w", __ractx.v3, __ractx.v5)
		panic(_ra9f6e75c0Return)
	}
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0If11() {
	if __ractx._ra9f6e75c0Cond12() {
		__ractx._ra9f6e75c0Then13()
	}
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0Else10() {
	__ractx._ra9f6e75c0If11()
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0Cond15() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0IfInit16() {
	_, __ractx.v8 = rand.Read(__ractx.v7[:])
}
