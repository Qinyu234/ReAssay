package world

import "os"

func (w *World) Remove(relative string) error {
	defer w.invalidateNames()
	path, err := w.resolve(relative, false)
	if err != nil {
		return err
	}
	if err := checkRegular(path); err != nil {
		return err
	}
	return os.Remove(path)
}
func (w *World) Rename(src, dst string) (result1 error) {
	__ractx := &_raf91109f3Ctx{v0: w, v1: src, v2: dst}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_raf91109f3RecoverReturn(value)
	}()
	defer func() {
		_raf91109f3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf91109f3Ctx struct {
	v0     *World
	v1     string
	v2     string
	t3     error
	v4     string
	v5     error
	v6     error
	v7     string
	v8     bool
	v9     os.FileInfo
	v10    error
	v11    os.FileInfo
	v12    error
	v13    error
	defers []func()
}

func (__ractx *_raf91109f3Ctx) _raf91109f3Step1() {
	__ractx.v4, __ractx.v5 = __ractx.v0.resolve(__ractx.v1, false)
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Cond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Then4() {
	{
		__ractx.t3 = __ractx.v5
		panic(_raf91109f3Return)
	}
}
func (__ractx *_raf91109f3Ctx) _raf91109f3If2() {
	if __ractx._raf91109f3Cond3() {
		__ractx._raf91109f3Then4()
	}
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Cond6() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raf91109f3Ctx) _raf91109f3IfInit7() {
	__ractx.v6 = checkRegular(__ractx.v4)
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Then8() {
	{
		__ractx.t3 = __ractx.v6
		panic(_raf91109f3Return)
	}
}
func (__ractx *_raf91109f3Ctx) _raf91109f3If5() {
	__ractx._raf91109f3IfInit7()
	if __ractx._raf91109f3Cond6() {
		__ractx._raf91109f3Then8()
	}
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Step9() {
	__ractx.v7, __ractx.v5 = __ractx.v0.resolveRenameTarget(__ractx.v2)
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Cond11() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Then12() {
	{
		__ractx.t3 = __ractx.v5
		panic(_raf91109f3Return)
	}
}
func (__ractx *_raf91109f3Ctx) _raf91109f3If10() {
	if __ractx._raf91109f3Cond11() {
		__ractx._raf91109f3Then12()
	}
}
