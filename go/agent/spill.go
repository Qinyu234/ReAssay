package agent

import "os"

func spillFile(content string) (string, error) {
	var lastErr error
	for _, dir := range spillDirs() {
		path, err := writeSpill(dir, content)
		if err == nil {
			return path, nil
		}
		lastErr = err
	}
	return "", lastErr
}
func writeSpill(dir, content string) (result1 string, result2 error) {
	__ractx := &_ra5147691cCtx{v0: dir, v1: content}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra5147691cRecoverReturn(value)
	}()
	defer func() {
		_ra5147691cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5147691cCtx struct {
	v0     string
	v1     string
	t2     string
	t3     error
	v4     error
	v5     *os.File
	v6     error
	v7     error
	defers []func()
}

func (__ractx *_ra5147691cCtx) _ra5147691cCond2() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra5147691cCtx) _ra5147691cIfInit3() {
	__ractx.v4 = os.MkdirAll(__ractx.v0, 0o700)
}
func (__ractx *_ra5147691cCtx) _ra5147691cThen4() {
	{
		__ractx.t2, __ractx.t3 = "", __ractx.v4
		panic(_ra5147691cReturn)
	}
}
func (__ractx *_ra5147691cCtx) _ra5147691cIf1() {
	__ractx._ra5147691cIfInit3()
	if __ractx._ra5147691cCond2() {
		__ractx._ra5147691cThen4()
	}
}
func (__ractx *_ra5147691cCtx) _ra5147691cStep5() {
	__ractx.v5, __ractx.v6 = os.CreateTemp(__ractx.v0, "out-*.log")
}
func (__ractx *_ra5147691cCtx) _ra5147691cCond7() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra5147691cCtx) _ra5147691cThen8() {
	{
		__ractx.t2, __ractx.t3 = "", __ractx.v6
		panic(_ra5147691cReturn)
	}
}
func (__ractx *_ra5147691cCtx) _ra5147691cIf6() {
	if __ractx._ra5147691cCond7() {
		__ractx._ra5147691cThen8()
	}
}
func (__ractx *_ra5147691cCtx) _ra5147691cCond10() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra5147691cCtx) _ra5147691cIfInit11() {
	_, __ractx.v7 = __ractx.v5.WriteString(__ractx.v1)
}
func (__ractx *_ra5147691cCtx) _ra5147691cThen12() {
	{
		__ractx.t2, __ractx.t3 = "", __ractx.v7
		panic(_ra5147691cReturn)
	}
}
func (__ractx *_ra5147691cCtx) _ra5147691cIf9() {
	__ractx._ra5147691cIfInit11()
	if __ractx._ra5147691cCond10() {
		__ractx._ra5147691cThen12()
	}
}
