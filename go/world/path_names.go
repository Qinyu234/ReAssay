package world

import (
	"os"
	"time"
)

type cachedNames struct {
	modTime time.Time
	exact   map[string]struct{}
	folded  map[string]string
}

func (w *World) directoryNames(dir string) (result1 *cachedNames, result2 error) {
	__ractx := &_ra37898e72Ctx{v0: w, v1: dir}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra37898e72RecoverReturn(value)
	}()
	defer func() {
		_ra37898e72RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra37898e72Ctx struct {
	v0     *World
	v1     string
	t2     *cachedNames
	t3     error
	v4     os.FileInfo
	v5     error
	v6     time.Time
	v7     *cachedNames
	v8     []os.DirEntry
	v9     *cachedNames
	v10    os.DirEntry
	v11    string
	v12    string
	v13    bool
	v14    os.FileInfo
	defers []func()
	t16    []os.DirEntry
}

func (__ractx *_ra37898e72Ctx) _ra37898e72Step1() {
	__ractx.v4, __ractx.v5 = os.Lstat(__ractx.v1)
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Cond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Then4() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v5
		panic(_ra37898e72Return)
	}
}
func (__ractx *_ra37898e72Ctx) _ra37898e72If2() {
	if __ractx._ra37898e72Cond3() {
		__ractx._ra37898e72Then4()
	}
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Cond6() bool {
	return isLinkInfo(__ractx.v4)
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Then7() {
	{
		__ractx.t2, __ractx.t3 = nil, linkError(__ractx.v1)
		panic(_ra37898e72Return)
	}
}
func (__ractx *_ra37898e72Ctx) _ra37898e72If5() {
	if __ractx._ra37898e72Cond6() {
		__ractx._ra37898e72Then7()
	}
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Cond9() bool {
	return !__ractx.v4.IsDir()
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Then10() {
	{
		__ractx.t2, __ractx.t3 = nil, ErrInvalidPath
		panic(_ra37898e72Return)
	}
}
func (__ractx *_ra37898e72Ctx) _ra37898e72If8() {
	if __ractx._ra37898e72Cond9() {
		__ractx._ra37898e72Then10()
	}
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Step11() {
	__ractx.v6 = __ractx.v4.ModTime()
	__ractx.v0.nameMu.Lock()
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Step12() {
	__ractx.v7 = __ractx.v0.names[__ractx.v1]
}
