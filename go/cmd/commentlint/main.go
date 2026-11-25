package main

import (
	"flag"
	"fmt"
	"os"
	"reassay/commentlint"
)

func main() {
	__ractx := &_ra8c03fa86Ctx{}
	defer func() {
		value := recover()
		_ra8c03fa86RecoverReturn(value)
	}()
	defer func() {
		_ra8c03fa86RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8c03fa86Ctx struct {
	v0     *string
	v1     []commentlint.Finding
	v2     error
	v3     commentlint.Finding
	defers []func()
	t5     []commentlint.Finding
}

func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86Step1() {
	__ractx.v0 = flag.String("root", ".", "root directory to scan")
	flag.Parse()
}
func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86Cond3() bool {
	return flag.NArg() > 0
}
func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86Step5() {
	fmt.Fprintln(os.Stderr, "usage: commentlint [-root <dir>]")
	os.Exit(2)
}
func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86Then4() {
	__ractx._ra8c03fa86Step5()
}
func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86If2() {
	if __ractx._ra8c03fa86Cond3() {
		__ractx._ra8c03fa86Then4()
	}
}
func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86Step6() {
	__ractx.v1, __ractx.v2 = commentlint.Scan(*__ractx.v0)
}
func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86Cond8() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86Step10() {
	fmt.Fprintln(os.Stderr, "comment check error:", __ractx.v2)
	os.Exit(2)
}
func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86Then9() {
	__ractx._ra8c03fa86Step10()
}
func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86If7() {
	if __ractx._ra8c03fa86Cond8() {
		__ractx._ra8c03fa86Then9()
	}
}
func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86RangeValue12() {
	__ractx.t5 = __ractx.v1
}
func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86Step14() {
	fmt.Printf("%s:%d:%d: %s\n", __ractx.v3.Path, __ractx.v3.Line, __ractx.v3.Column, __ractx.v3.Text)
}
func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86Loop13() {
	__ractx._ra8c03fa86Step14()
}
func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86Range11() {
	__ractx._ra8c03fa86RangeValue12()
	for _, __ractx.v3 = range __ractx.t5 {
		if _ra8c03fa86RunLoop(1, func() {
			__ractx._ra8c03fa86Loop13()
		}) {
			return
		}
	}
}
func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86Cond16() bool {
	return len(__ractx.v1) > 0
}
func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86Step18() {
	fmt.Printf("comment check failed: %d finding(s)\n", len(__ractx.v1))
	os.Exit(1)
}
func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86Then17() {
	__ractx._ra8c03fa86Step18()
}
