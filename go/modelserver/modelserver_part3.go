package modelserver

import (
	"fmt"
	"os"
	"strings"
)

type _ra6e65c2e8Ctx struct {
	v0     *ledger
	t1     int
	t2     error
	v3     []byte
	v4     error
	v5     int
	v6     string
	defers []func()
	t8     []string
}

func (__ractx *_ra6e65c2e8Ctx) _ra6e65c2e8Step1() {
	__ractx.v3, __ractx.v4 = os.ReadFile(__ractx.v0.path)
}
func (__ractx *_ra6e65c2e8Ctx) _ra6e65c2e8Cond3() bool {
	return os.IsNotExist(__ractx.v4)
}
func (__ractx *_ra6e65c2e8Ctx) _ra6e65c2e8Then4() {
	{
		__ractx.t1, __ractx.t2 = 0, nil
		panic(_ra6e65c2e8Return)
	}
}
func (__ractx *_ra6e65c2e8Ctx) _ra6e65c2e8If2() {
	if __ractx._ra6e65c2e8Cond3() {
		__ractx._ra6e65c2e8Then4()
	}
}
func (__ractx *_ra6e65c2e8Ctx) _ra6e65c2e8Cond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra6e65c2e8Ctx) _ra6e65c2e8Then7() {
	{
		__ractx.t1, __ractx.t2 = 0, fmt.Errorf("modelserver: read usage ledger: %w", __ractx.v4)
		panic(_ra6e65c2e8Return)
	}
}
func (__ractx *_ra6e65c2e8Ctx) _ra6e65c2e8If5() {
	if __ractx._ra6e65c2e8Cond6() {
		__ractx._ra6e65c2e8Then7()
	}
}
func (__ractx *_ra6e65c2e8Ctx) _ra6e65c2e8Step8() {
	__ractx.v5 = 0
}
func (__ractx *_ra6e65c2e8Ctx) _ra6e65c2e8RangeValue10() {
	__ractx.t8 = strings.Split(string(__ractx.v3), "\n")
}
func (__ractx *_ra6e65c2e8Ctx) _ra6e65c2e8Cond13() bool {
	return strings.TrimSpace(__ractx.v6) != ""
}
func (__ractx *_ra6e65c2e8Ctx) _ra6e65c2e8Step15() {
	__ractx.v5++
}
func (__ractx *_ra6e65c2e8Ctx) _ra6e65c2e8Then14() {
	__ractx._ra6e65c2e8Step15()
}
func (__ractx *_ra6e65c2e8Ctx) _ra6e65c2e8If12() {
	if __ractx._ra6e65c2e8Cond13() {
		__ractx._ra6e65c2e8Then14()
	}
}
func (__ractx *_ra6e65c2e8Ctx) _ra6e65c2e8Loop11() {
	__ractx._ra6e65c2e8If12()
}
func (__ractx *_ra6e65c2e8Ctx) _ra6e65c2e8Range9() {
	__ractx._ra6e65c2e8RangeValue10()
	for _, __ractx.v6 = range __ractx.t8 {
		if _ra6e65c2e8RunLoop(1, func() {
			__ractx._ra6e65c2e8Loop11()
		}) {
			return
		}
	}
}
func (__ractx *_ra6e65c2e8Ctx) execute() {
	__ractx._ra6e65c2e8Step1()
	__ractx._ra6e65c2e8If2()
	__ractx._ra6e65c2e8If5()
	__ractx._ra6e65c2e8Step8()
	__ractx._ra6e65c2e8Range9()
	{
		__ractx.t1, __ractx.t2 = __ractx.v5, nil
		panic(_ra6e65c2e8Return)
	}
}

var _ra6e65c2e8Return = &struct{}{}
