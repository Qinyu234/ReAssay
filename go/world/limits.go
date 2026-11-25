package world

import (
	"fmt"
	"os"
	"strconv"
)

const defaultMaxFiles = 200000

func MaxFiles() (result1 int, result2 error) {
	__ractx := &_rad926ecafCtx{}
	defer func() {
		value := recover()
		result1 = __ractx.t0
		result2 = __ractx.t1
		_rad926ecafRecoverReturn(value)
	}()
	defer func() {
		_rad926ecafRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rad926ecafCtx struct {
	t0     int
	t1     error
	v2     string
	v3     int
	v4     error
	defers []func()
}

func (__ractx *_rad926ecafCtx) _rad926ecafStep1() {
	__ractx.v2 = os.Getenv("REASSAY_MAX_FILES")
}
func (__ractx *_rad926ecafCtx) _rad926ecafCond3() bool {
	return __ractx.v2 == ""
}
func (__ractx *_rad926ecafCtx) _rad926ecafThen4() {
	{
		__ractx.t0, __ractx.t1 = defaultMaxFiles, nil
		panic(_rad926ecafReturn)
	}
}
func (__ractx *_rad926ecafCtx) _rad926ecafIf2() {
	if __ractx._rad926ecafCond3() {
		__ractx._rad926ecafThen4()
	}
}
func (__ractx *_rad926ecafCtx) _rad926ecafStep5() {
	__ractx.v3, __ractx.v4 = strconv.Atoi(__ractx.v2)
}
func (__ractx *_rad926ecafCtx) _rad926ecafCond7() bool {
	return __ractx.v4 != nil || __ractx.v3 <= 0
}
func (__ractx *_rad926ecafCtx) _rad926ecafThen8() {
	{
		__ractx.t0, __ractx.t1 = 0,
			fmt.Errorf("environment variable REASSAY_MAX_FILES=%q is invalid: a posi"+
				"tive integer is required (for example 200000)", __ractx.v2)
		panic(_rad926ecafReturn)
	}
}
func (__ractx *_rad926ecafCtx) _rad926ecafIf6() {
	if __ractx._rad926ecafCond7() {
		__ractx._rad926ecafThen8()
	}
}
func (__ractx *_rad926ecafCtx) execute() {
	__ractx._rad926ecafStep1()
	__ractx._rad926ecafIf2()
	__ractx._rad926ecafStep5()
	__ractx._rad926ecafIf6()
	{
		__ractx.t0, __ractx.t1 = __ractx.v3, nil
		panic(_rad926ecafReturn)
	}
}

var _rad926ecafReturn = &struct{}{}

type _rad926ecafLoop struct {
	id        int
	breakLoop bool
}

func _rad926ecafRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad926ecafRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad926ecafReturn {
		panic(value)
	}
}
