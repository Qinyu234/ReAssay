package world

import (
	"os"
	"path/filepath"
	"sync"
)

func removeParallel(root string) (result1 error) {
	__ractx := &_rab182c135Ctx{v0: root}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rab182c135RecoverReturn(value)
	}()
	defer func() {
		_rab182c135RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab182c135Ctx struct {
	v0     string
	t1     error
	v2     []os.DirEntry
	v3     error
	v4     chan error
	v5     sync.WaitGroup
	v6     os.DirEntry
	v7     string
	v8     error
	defers []func()
	t10    []os.DirEntry
	t11    chan error
}

func (__ractx *_rab182c135Ctx) _rab182c135Step1() {
	__ractx.v2, __ractx.v3 = os.ReadDir(__ractx.v0)
}
func (__ractx *_rab182c135Ctx) _rab182c135Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rab182c135Ctx) _rab182c135Cond6() bool {
	return os.IsNotExist(__ractx.v3)
}
func (__ractx *_rab182c135Ctx) _rab182c135Then7() {
	{
		__ractx.t1 = nil
		panic(_rab182c135Return)
	}
}
func (__ractx *_rab182c135Ctx) _rab182c135If5() {
	if __ractx._rab182c135Cond6() {
		__ractx._rab182c135Then7()
	}
}
func (__ractx *_rab182c135Ctx) _rab182c135Then4() {
	__ractx._rab182c135If5()
	{
		__ractx.t1 = __ractx.v3
		panic(_rab182c135Return)
	}
}
func (__ractx *_rab182c135Ctx) _rab182c135If2() {
	if __ractx._rab182c135Cond3() {
		__ractx._rab182c135Then4()
	}
}
func (__ractx *_rab182c135Ctx) _rab182c135Step8() {
	__ractx.v4 = make(chan error, len(__ractx.v2))
}
func (__ractx *_rab182c135Ctx) _rab182c135RangeValue10() {
	__ractx.t10 = __ractx.v2
}
func (__ractx *_rab182c135Ctx) _rab182c135Step12() {
	__ractx.v7 = filepath.Join(__ractx.v0, __ractx.v6.Name())
}
func (__ractx *_rab182c135Ctx) _rab182c135Cond14() bool {
	return __ractx.v6.IsDir()
}
func (__ractx *_rab182c135Ctx) _rab182c135Step16() {
	__ractx.v5.Add(1)
}
func (__ractx *_rab182c135Ctx) _rab182c135Step17() {
	go func() {
		defer __ractx.v5.Done()
		__ractx.v4 <- removeParallel(__ractx.v7)
	}()
}
func (__ractx *_rab182c135Ctx) _rab182c135Then15() {
	__ractx._rab182c135Step16()
	__ractx._rab182c135Step17()
	panic(_rab182c135Loop{id: 1, breakLoop: false})
}
func (__ractx *_rab182c135Ctx) _rab182c135If13() {
	if __ractx._rab182c135Cond14() {
		__ractx._rab182c135Then15()
	}
}
