package store

import "path/filepath"

func (__ractx *_ra9f106fecCtx) _ra9f106fecStep1() {
	__ractx.v1 = __ractx.v0.TempDir()
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecStep2() {
	__ractx.v0.Setenv("REASSAY_HOME", __ractx.v1)
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecStep3() {
	__ractx.v2 = filepath.Join(__ractx.v1, "reassay.db")
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecStep4() {
	__ractx.v3 = filepath.Join(__ractx.v0.TempDir(), "a.db")
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecStep5() {
	__ractx.v4 = []struct {
		url  string
		want string
	}{{"", __ractx.v2}, {__ractx.v3, __ractx.v3}}
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecRangeValue7() {
	__ractx.t13 = __ractx.v4
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecStep9() {
	__ractx.v6, __ractx.v7 = databasePath(__ractx.v5.url)
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecCond11() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecStep13() {
	__ractx.v0.Errorf("databasePath(%q): %v", __ractx.v5.url, __ractx.v7)
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecThen12() {
	__ractx._ra9f106fecStep13()
	panic(_ra9f106fecLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecIf10() {
	if __ractx._ra9f106fecCond11() {
		__ractx._ra9f106fecThen12()
	}
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecCond15() bool {
	return __ractx.v6 != __ractx.v5.want
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecStep17() {
	__ractx.v0.Errorf("databasePath(%q) = %q, want %q", __ractx.v5.url, __ractx.v6, __ractx.v5.want)
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecThen16() {
	__ractx._ra9f106fecStep17()
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecIf14() {
	if __ractx._ra9f106fecCond15() {
		__ractx._ra9f106fecThen16()
	}
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecLoop8() {
	__ractx._ra9f106fecStep9()
	__ractx._ra9f106fecIf10()
	__ractx._ra9f106fecIf14()
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecRange6() {
	__ractx._ra9f106fecRangeValue7()
	for _, __ractx.v5 = range __ractx.t13 {
		if _ra9f106fecRunLoop(1, func() {
			__ractx._ra9f106fecLoop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecStep18() {
	__ractx.v8 = []struct {
		url  string
		says string
	}{{"sqlite:/tmp/a.db", "unrecognized database URL"},
		{"mysql://u:p@localhost/db", "unrecognized database URL"}, {"http://127.0.0.1/db", "unrecognized database URL"}}
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecRangeValue20() {
	__ractx.t14 = __ractx.v8
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecStep22() {
	__ractx.v10, __ractx.v11 = databasePath(__ractx.v9.url)
}
