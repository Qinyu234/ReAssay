package filesystem

import "context"

func (__ractx *_ra285c1380Ctx) _ra285c1380Step1() {
	__ractx.v1 = "package p\nfunc F( ){\nreturn\n}\n"
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Step2() {
	__ractx.v2, __ractx.v3, __ractx.v4 = newManager(__ractx.v0, map[string]string{"p.go": __ractx.v1})
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Step3() {
	__ractx.v5, __ractx.v6 = __ractx.v3.Capture()
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Cond5() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Step7() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Then6() {
	__ractx._ra285c1380Step7()
}
func (__ractx *_ra285c1380Ctx) _ra285c1380If4() {
	if __ractx._ra285c1380Cond5() {
		__ractx._ra285c1380Then6()
	}
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Step8() {
	__ractx.v7 = __ractx.v2.Run(context.Background(), "gofmt -w p.go", "call-fmt")
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Cond10() bool {
	return __ractx.v7.Err != nil
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Step12() {
	__ractx.v0.Fatalf("gofmt: %v", __ractx.v7.Err)
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Then11() {
	__ractx._ra285c1380Step12()
}
func (__ractx *_ra285c1380Ctx) _ra285c1380If9() {
	if __ractx._ra285c1380Cond10() {
		__ractx._ra285c1380Then11()
	}
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Cond14() bool {
	return __ractx.v7.Exit != 0
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Step16() {
	__ractx.v0.Fatalf("gofmt exit code %d: %s", __ractx.v7.Exit, __ractx.v7.Output)
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Then15() {
	__ractx._ra285c1380Step16()
}
func (__ractx *_ra285c1380Ctx) _ra285c1380If13() {
	if __ractx._ra285c1380Cond14() {
		__ractx._ra285c1380Then15()
	}
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Step17() {
	__ractx.v8, __ractx.v6 = __ractx.v4.Records()
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Cond19() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Step21() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Then20() {
	__ractx._ra285c1380Step21()
}
func (__ractx *_ra285c1380Ctx) _ra285c1380If18() {
	if __ractx._ra285c1380Cond19() {
		__ractx._ra285c1380Then20()
	}
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Cond23() bool {
	return len(__ractx.v8) != 1
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Step25() {
	__ractx.v0.Fatalf("gofmt changed files but there are %d records", len(__ractx.v8))
}
