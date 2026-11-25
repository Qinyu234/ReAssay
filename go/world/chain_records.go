package world

import (
	"os"
	"strings"
)

func (c *Chain) Records() ([]Record, error) {
	return c.records(false)
}
func (c *Chain) records(strict bool) (result1 []Record, result2 error) {
	__ractx := &_ra380c9aeCtx{v0: c, v1: strict}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra380c9aeRecoverReturn(value)
	}()
	defer func() {
		_ra380c9aeRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra380c9aeCtx struct {
	v0     *Chain
	v1     bool
	t2     []Record
	t3     error
	v4     []byte
	v5     error
	v6     string
	v7     string
	v8     int
	v9     []string
	v10    []Record
	v11    int
	v12    string
	v13    Record
	v14    error
	defers []func()
	t16    []string
}

func (__ractx *_ra380c9aeCtx) _ra380c9aeStep1() {
	__ractx.v4, __ractx.v5 = os.ReadFile(__ractx.v0.path)
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeCond3() bool {
	return os.IsNotExist(__ractx.v5)
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeThen4() {
	{
		__ractx.t2, __ractx.t3 = nil, nil
		panic(_ra380c9aeReturn)
	}
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeIf2() {
	if __ractx._ra380c9aeCond3() {
		__ractx._ra380c9aeThen4()
	}
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeCond6() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeThen7() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v5
		panic(_ra380c9aeReturn)
	}
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeIf5() {
	if __ractx._ra380c9aeCond6() {
		__ractx._ra380c9aeThen7()
	}
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeStep8() {
	__ractx.v6 = string(__ractx.v4)
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeCond10() bool {
	return __ractx.v6 == ""
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeThen11() {
	{
		__ractx.t2, __ractx.t3 = nil, nil
		panic(_ra380c9aeReturn)
	}
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeIf9() {
	if __ractx._ra380c9aeCond10() {
		__ractx._ra380c9aeThen11()
	}
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeStep12() {
	__ractx.v7 = __ractx.v6
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeCond14() bool {
	return !strings.HasSuffix(__ractx.v6, "\n")
}
