package modelserver_test

import "time"

func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step8() {
	__ractx.v7 = make(chan struct{})
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step9() {
	go func() {
		defer close(__ractx.v7)
		_, _, _ = send(__ractx.v3, __ractx.v1.Token(), __ractx.v5)
	}()
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step10() {
	__ractx.v8 = time.Now().Add(2 * time.Second)
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Cond12() bool {
	return __ractx.v2.Hits() == 0 && time.Now().Before(__ractx.v8)
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step14() {
	time.Sleep(5 * time.Millisecond)
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Loop13() {
	__ractx._ra480c2f33Step14()
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33For11() {
	for __ractx._ra480c2f33Cond12() {
		if _ra480c2f33RunLoop(1, func() {
			__ractx._ra480c2f33Loop13()
		}) {
			return
		}
	}
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Cond16() bool {
	return __ractx.v2.Hits() != 1
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step18() {
	__ractx.v0.Fatalf("the first request did not reach the vendor: hits=%d", __ractx.v2.Hits())
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Then17() {
	__ractx._ra480c2f33Step18()
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33If15() {
	if __ractx._ra480c2f33Cond16() {
		__ractx._ra480c2f33Then17()
	}
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step19() {
	__ractx.v9 = make(chan struct{})
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step20() {
	go func() {
		defer close(__ractx.v9)
		_, _, _ = send(__ractx.v3, __ractx.v1.Token(), __ractx.v6)
	}()
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step21() {
	time.Sleep(150 * time.Millisecond)
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Cond23() bool {
	return __ractx.v10 != 1
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33IfInit24() {
	__ractx.v10 = __ractx.v2.Hits()
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step26() {
	__ractx.v0.Fatalf("the seat count is 1, so the second request should not have r"+
		"eached the vendor yet: hits=%d", __ractx.v10)
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Then25() {
	__ractx._ra480c2f33Step26()
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33If22() {
	__ractx._ra480c2f33IfInit24()
	if __ractx._ra480c2f33Cond23() {
		__ractx._ra480c2f33Then25()
	}
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Step27() {
	close(__ractx.v4)
	<-__ractx.v7
	<-__ractx.v9
}
func (__ractx *_ra480c2f33Ctx) _ra480c2f33Cond29() bool {
	return __ractx.v11 != 1
}
