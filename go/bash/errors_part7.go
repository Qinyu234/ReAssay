package bash

import (
	"sort"
	"strings"
)

func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9Step1() {
	__ractx.v2 = []string{__ractx.v0}
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9Cond3() bool {
	return __ractx.v3 != __ractx.v0
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9IfInit4() {
	__ractx.v3 = strings.ReplaceAll(__ractx.v0, `\`, "/")
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9Step6() {
	__ractx.v2 = append(__ractx.v2, __ractx.v3)
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9Then5() {
	__ractx._rad3f0aaf9Step6()
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9If2() {
	__ractx._rad3f0aaf9IfInit4()
	if __ractx._rad3f0aaf9Cond3() {
		__ractx._rad3f0aaf9Then5()
	}
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9Step7() {
	__ractx.v4 = make(map[string]bool)
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9Step8() {
	__ractx.v6 = func(text string, escaped bool) {
		if text == "" || __ractx.v4[text] {
			return
		}
		__ractx.v4[text] = true
		__ractx.v5 = append(__ractx.v5, hostRootPattern{text: text, escaped: escaped})
	}
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9RangeValue10() {
	__ractx.t10 = __ractx.v2
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9Step12() {
	__ractx.v6(__ractx.v7+`\`, false)
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9Step13() {
	__ractx.v6(__ractx.v7+"/", false)
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9Cond15() bool {
	return __ractx.v8 != __ractx.v7
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9IfInit16() {
	__ractx.v8 = strings.ReplaceAll(__ractx.v7, `\`, `\\`)
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9Step18() {
	__ractx.v6(__ractx.v8+`\\`, true)
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9Step19() {
	__ractx.v6(__ractx.v8, true)
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9Then17() {
	__ractx._rad3f0aaf9Step18()
	__ractx._rad3f0aaf9Step19()
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9If14() {
	__ractx._rad3f0aaf9IfInit16()
	if __ractx._rad3f0aaf9Cond15() {
		__ractx._rad3f0aaf9Then17()
	}
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9Step20() {
	__ractx.v6(__ractx.v7, false)
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9Loop11() {
	__ractx._rad3f0aaf9Step12()
	__ractx._rad3f0aaf9Step13()
	__ractx._rad3f0aaf9If14()
	__ractx._rad3f0aaf9Step20()
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9Range9() {
	__ractx._rad3f0aaf9RangeValue10()
	for _, __ractx.v7 = range __ractx.t10 {
		if _rad3f0aaf9RunLoop(1, func() {
			__ractx._rad3f0aaf9Loop11()
		}) {
			return
		}
	}
}
func (__ractx *_rad3f0aaf9Ctx) _rad3f0aaf9Step21() {
	sort.SliceStable(__ractx.v5, func(i, j int) bool {
		return len(__ractx.v5[i].text) > len(__ractx.v5[j].text)
	})
}
