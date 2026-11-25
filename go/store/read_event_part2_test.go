package store

import "reflect"

func (__ractx *_rab816ebf0Ctx) _rab816ebf0Step17() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Then16() {
	__ractx._rab816ebf0Step17()
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0If14() {
	if __ractx._rab816ebf0Cond15() {
		__ractx._rab816ebf0Then16()
	}
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Cond19() bool {
	return len(__ractx.v7.Events) != 5
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Step21() {
	__ractx.v0.Fatalf("read %d records, want 5", len(__ractx.v7.Events))
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Then20() {
	__ractx._rab816ebf0Step21()
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0If18() {
	if __ractx._rab816ebf0Cond19() {
		__ractx._rab816ebf0Then20()
	}
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0RangeValue23() {
	__ractx.t13 = __ractx.v7.Events
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Cond26() bool {
	return __ractx.v9.Seq != int64(__ractx.v8)
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Step28() {
	__ractx.v0.Fatalf("record %d has seq = %d, want %d (must strictly increase acro"+
		"ss interleaved reads and writes)", __ractx.v8, __ractx.v9.Seq, __ractx.v8)
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Then27() {
	__ractx._rab816ebf0Step28()
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0If25() {
	if __ractx._rab816ebf0Cond26() {
		__ractx._rab816ebf0Then27()
	}
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Loop24() {
	__ractx._rab816ebf0If25()
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Range22() {
	__ractx._rab816ebf0RangeValue23()
	for __ractx.v8, __ractx.v9 = range __ractx.t13 {
		if _rab816ebf0RunLoop(1, func() {
			__ractx._rab816ebf0Loop24()
		}) {
			return
		}
	}
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Cond30() bool {
	return __ractx.v7.Events[1].Read == nil || !reflect.DeepEqual(*__ractx.v7.Events[1].Read, __ractx.v4)
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Step32() {
	__ractx.v0.Fatalf("the first read event lost fields: %+v", __ractx.v7.Events[1].Read)
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Then31() {
	__ractx._rab816ebf0Step32()
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0If29() {
	if __ractx._rab816ebf0Cond30() {
		__ractx._rab816ebf0Then31()
	}
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Cond34() bool {
	return __ractx.v7.Events[3].Read == nil || !reflect.DeepEqual(*__ractx.v7.Events[3].Read, __ractx.v5)
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Step36() {
	__ractx.v0.Fatalf("the second read event lost fields: %+v", __ractx.v7.Events[3].Read)
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Then35() {
	__ractx._rab816ebf0Step36()
}
