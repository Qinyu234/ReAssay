package world

import "fmt"

func (c *Chain) Verify() error {
	return c.WithWriteLock(func() error {
		records, err := c.records(true)
		if err != nil {
			return err
		}
		return verifyRecords(records)
	})
}
func verifyRecords(records []Record) (result1 error) {
	__ractx := &_ra3b3c780bCtx{v0: records}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra3b3c780bRecoverReturn(value)
	}()
	defer func() {
		_ra3b3c780bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra3b3c780bCtx struct {
	v0     []Record
	t1     error
	v2     string
	v3     int
	v4     Record
	v5     int
	v6     int64
	v7     string
	v8     error
	defers []func()
	t10    []Record
}

func (__ractx *_ra3b3c780bCtx) _ra3b3c780bStep1() {
	__ractx.v2 = ""
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bRangeValue3() {
	__ractx.t10 = __ractx.v0
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bStep5() {
	__ractx.v5 = __ractx.v3 + 1
	__ractx.v6 = int64(__ractx.v5)
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bCond7() bool {
	return __ractx.v4.Seq != __ractx.v6
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bThen8() {
	{
		__ractx.t1 = fmt.Errorf("chain line %d: seq = %d, want %d", __ractx.v5, __ractx.v4.Seq, __ractx.v6)
		panic(_ra3b3c780bReturn)
	}
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bIf6() {
	if __ractx._ra3b3c780bCond7() {
		__ractx._ra3b3c780bThen8()
	}
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bCond10() bool {
	return __ractx.v4.Hash == ""
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bThen11() {
	{
		__ractx.t1 = fmt.Errorf("%w: line %d (seq %d)", ErrLegacyChain, __ractx.v5, __ractx.v4.Seq)
		panic(_ra3b3c780bReturn)
	}
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bIf9() {
	if __ractx._ra3b3c780bCond10() {
		__ractx._ra3b3c780bThen11()
	}
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bCond13() bool {
	return __ractx.v4.Prev != __ractx.v2
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bThen14() {
	{
		__ractx.t1 = fmt.Errorf("chain line %d (seq %d): prev = %q, want %q",
			__ractx.v5, __ractx.v4.Seq, __ractx.v4.Prev, __ractx.v2)
		panic(_ra3b3c780bReturn)
	}
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bIf12() {
	if __ractx._ra3b3c780bCond13() {
		__ractx._ra3b3c780bThen14()
	}
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bStep15() {
	__ractx.v7, __ractx.v8 = __ractx.v4.digest()
}
