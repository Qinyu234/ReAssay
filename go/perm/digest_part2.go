package perm

import "sort"

func (__ractx *_ra17b01b00Ctx) _ra17b01b00Else11() {
	__ractx._ra17b01b00Step12()
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Step13() {
	writeDigestString(__ractx.v2, "auth.net")
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Cond15() bool {
	return __ractx.v0.opts.Net
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Step17() {
	writeDigestInt(__ractx.v2, 1)
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Then16() {
	__ractx._ra17b01b00Step17()
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00If14() {
	if __ractx._ra17b01b00Cond15() {
		__ractx._ra17b01b00Then16()
		return
	} else {
		__ractx._ra17b01b00Else18()
	}
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Step19() {
	writeDigestInt(__ractx.v2, 0)
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Else18() {
	__ractx._ra17b01b00Step19()
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Step20() {
	writeDigestString(__ractx.v2, "auth.max_bytes")
	writeDigestInt(__ractx.v2, __ractx.v0.opts.MaxBytes)
	writeDigestString(__ractx.v2, "auth.max_atoms")
	writeDigestInt(__ractx.v2, int64(__ractx.v0.opts.MaxAtoms))
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00RangeValue22() {
	__ractx.t10 = []struct {
		label  string
		values []string
	}{{"auth.read", __ractx.v0.opts.Read}, {"auth.write", __ractx.v0.opts.Write}, {"auth.exec", __ractx.v0.opts.Exec}}
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Step24() {
	__ractx.v6 = append([]string(nil), __ractx.v5.values...)
	sort.Strings(__ractx.v6)
	writeDigestString(__ractx.v2, __ractx.v5.label)
	writeDigestInt(__ractx.v2, int64(len(__ractx.v6)))
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00RangeValue26() {
	__ractx.t11 = __ractx.v6
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Step28() {
	writeDigestString(__ractx.v2, __ractx.v7)
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Loop27() {
	__ractx._ra17b01b00Step28()
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Range25() {
	__ractx._ra17b01b00RangeValue26()
	for _, __ractx.v7 = range __ractx.t11 {
		if _ra17b01b00RunLoop(3, func() {
			__ractx._ra17b01b00Loop27()
		}) {
			return
		}
	}
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Loop23() {
	__ractx._ra17b01b00Step24()
	__ractx._ra17b01b00Range25()
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Range21() {
	__ractx._ra17b01b00RangeValue22()
	for _, __ractx.v5 = range __ractx.t10 {
		if _ra17b01b00RunLoop(2, func() {
			__ractx._ra17b01b00Loop23()
		}) {
			return
		}
	}
}
