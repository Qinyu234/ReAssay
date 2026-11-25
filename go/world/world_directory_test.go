package world

import "testing"

func TestRmdirRefusesRegularFile(t *testing.T) {
	__ractx := &_ra5fc16d0eCtx{v0: t}
	defer func() {
		value := recover()
		_ra5fc16d0eRecoverReturn(value)
	}()
	defer func() {
		_ra5fc16d0eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra5fc16d0eCtx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	v4     string
	v5     error
	defers []func()
}

func (__ractx *_ra5fc16d0eCtx) _ra5fc16d0eStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_ra5fc16d0eCtx) _ra5fc16d0eCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra5fc16d0eCtx) _ra5fc16d0eIfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("f.txt", []byte("x"))
}
func (__ractx *_ra5fc16d0eCtx) _ra5fc16d0eStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra5fc16d0eCtx) _ra5fc16d0eThen5() {
	__ractx._ra5fc16d0eStep6()
}
func (__ractx *_ra5fc16d0eCtx) _ra5fc16d0eIf2() {
	__ractx._ra5fc16d0eIfInit4()
	if __ractx._ra5fc16d0eCond3() {
		__ractx._ra5fc16d0eThen5()
	}
}
func (__ractx *_ra5fc16d0eCtx) _ra5fc16d0eCond8() bool {
	return __ractx.v3 == nil
}
func (__ractx *_ra5fc16d0eCtx) _ra5fc16d0eIfInit9() {
	__ractx.v3 = __ractx.v1.RemoveDir("f.txt")
}
func (__ractx *_ra5fc16d0eCtx) _ra5fc16d0eStep11() {
	__ractx.v0.Fatal("rmdir removed a regular file")
}
func (__ractx *_ra5fc16d0eCtx) _ra5fc16d0eThen10() {
	__ractx._ra5fc16d0eStep11()
}
func (__ractx *_ra5fc16d0eCtx) _ra5fc16d0eIf7() {
	__ractx._ra5fc16d0eIfInit9()
	if __ractx._ra5fc16d0eCond8() {
		__ractx._ra5fc16d0eThen10()
	}
}
func (__ractx *_ra5fc16d0eCtx) _ra5fc16d0eStep12() {
	__ractx.v4, __ractx.v5 = __ractx.v1.Read("f.txt")
}
func (__ractx *_ra5fc16d0eCtx) _ra5fc16d0eCond14() bool {
	return __ractx.v5 != nil || __ractx.v4 != "x"
}
func (__ractx *_ra5fc16d0eCtx) _ra5fc16d0eStep16() {
	__ractx.v0.Fatalf("file was modified: %q, %v", __ractx.v4, __ractx.v5)
}
func (__ractx *_ra5fc16d0eCtx) _ra5fc16d0eThen15() {
	__ractx._ra5fc16d0eStep16()
}
func (__ractx *_ra5fc16d0eCtx) _ra5fc16d0eIf13() {
	if __ractx._ra5fc16d0eCond14() {
		__ractx._ra5fc16d0eThen15()
	}
}
func (__ractx *_ra5fc16d0eCtx) execute() {
	__ractx._ra5fc16d0eStep1()
	__ractx._ra5fc16d0eIf2()
	__ractx._ra5fc16d0eIf7()
	__ractx._ra5fc16d0eStep12()
	__ractx._ra5fc16d0eIf13()
}

var _ra5fc16d0eReturn = &struct{}{}
