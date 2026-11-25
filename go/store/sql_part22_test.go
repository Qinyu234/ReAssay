package store

import (
	"testing"
	"time"
)

type _ra850701ccCtx struct {
	v0     *testing.T
	v1     *Store
	v2     int64
	v3     error
	v4     error
	defers []func()
}

func (__ractx *_ra850701ccCtx) _ra850701ccStep1() {
	__ractx.v1 = openSQLite(__ractx.v0)
}
func (__ractx *_ra850701ccCtx) _ra850701ccStep2() {
	__ractx.v2 = time.Now().UnixMilli()
}
func (__ractx *_ra850701ccCtx) _ra850701ccCond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra850701ccCtx) _ra850701ccIfInit5() {
	_, __ractx.v3 = __ractx.v1.db.Exec(__ractx.v1.q(sqlInsertSession),
		"s1", "deepseek", "flash", "--a--", "/a", __ractx.v2, __ractx.v2)
}
func (__ractx *_ra850701ccCtx) _ra850701ccStep7() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra850701ccCtx) _ra850701ccThen6() {
	__ractx._ra850701ccStep7()
}
func (__ractx *_ra850701ccCtx) _ra850701ccIf3() {
	__ractx._ra850701ccIfInit5()
	if __ractx._ra850701ccCond4() {
		__ractx._ra850701ccThen6()
	}
}
func (__ractx *_ra850701ccCtx) _ra850701ccStep8() {
	_, __ractx.v4 = __ractx.v1.db.Exec(__ractx.v1.q(sqlInsertSession),
		"s1", "deepseek", "flash", "--a--", "/a", __ractx.v2, __ractx.v2)
}
func (__ractx *_ra850701ccCtx) _ra850701ccCond10() bool {
	return __ractx.v4 == nil
}
func (__ractx *_ra850701ccCtx) _ra850701ccStep12() {
	__ractx.v0.Fatal("duplicate primary key did not report an error")
}
func (__ractx *_ra850701ccCtx) _ra850701ccThen11() {
	__ractx._ra850701ccStep12()
}
func (__ractx *_ra850701ccCtx) _ra850701ccIf9() {
	if __ractx._ra850701ccCond10() {
		__ractx._ra850701ccThen11()
	}
}
func (__ractx *_ra850701ccCtx) _ra850701ccCond14() bool {
	return !isUnique(__ractx.v4)
}
func (__ractx *_ra850701ccCtx) _ra850701ccStep16() {
	__ractx.v0.Fatalf("primary key conflict not recognized: %v", __ractx.v4)
}
func (__ractx *_ra850701ccCtx) _ra850701ccThen15() {
	__ractx._ra850701ccStep16()
}
func (__ractx *_ra850701ccCtx) _ra850701ccIf13() {
	if __ractx._ra850701ccCond14() {
		__ractx._ra850701ccThen15()
	}
}
func (__ractx *_ra850701ccCtx) execute() {
	__ractx._ra850701ccStep1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra850701ccStep2()
	__ractx._ra850701ccIf3()
	__ractx._ra850701ccStep8()
	__ractx._ra850701ccIf9()
	__ractx._ra850701ccIf13()
}

var _ra850701ccReturn = &struct{}{}

type _ra850701ccLoop struct {
	id        int
	breakLoop bool
}
