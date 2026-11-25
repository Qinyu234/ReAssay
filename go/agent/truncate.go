package agent

import (
	"fmt"
	"strings"
)

const (
	maxLines = 2000
	maxBytes = 50 * 1024
)

var truncateNote = fmt.Sprintf("[output truncated: only the last %d lines / at most %dKB wer"+
	"e kept. For the full content, rerun with a narrower command,"+
	" or page through it with head, tail, or sed -n.]", maxLines, maxBytes/1024)

func truncate(out string) (result1 Result) {
	__ractx := &_ra9522f219Ctx{v0: out}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra9522f219RecoverReturn(value)
	}()
	defer func() {
		_ra9522f219RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra9522f219Ctx struct {
	v0     string
	t1     Result
	v2     string
	v3     error
	v4     []string
	v5     string
	defers []func()
}

func (__ractx *_ra9522f219Ctx) _ra9522f219Cond2() bool {
	return len(__ractx.v0) <= maxBytes && strings.Count(__ractx.v0, "\n") <= maxLines
}
func (__ractx *_ra9522f219Ctx) _ra9522f219Then3() {
	{
		__ractx.t1 = Result{Output: __ractx.v0}
		panic(_ra9522f219Return)
	}
}
func (__ractx *_ra9522f219Ctx) _ra9522f219If1() {
	if __ractx._ra9522f219Cond2() {
		__ractx._ra9522f219Then3()
	}
}
func (__ractx *_ra9522f219Ctx) _ra9522f219Step4() {
	__ractx.v2, __ractx.v3 = spillFile(__ractx.v0)
}
func (__ractx *_ra9522f219Ctx) _ra9522f219Cond6() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra9522f219Ctx) _ra9522f219Step8() {
	__ractx.v2 = ""
}
func (__ractx *_ra9522f219Ctx) _ra9522f219Then7() {
	__ractx._ra9522f219Step8()
}
func (__ractx *_ra9522f219Ctx) _ra9522f219If5() {
	if __ractx._ra9522f219Cond6() {
		__ractx._ra9522f219Then7()
	}
}
func (__ractx *_ra9522f219Ctx) _ra9522f219Step9() {
	__ractx.v4 = strings.Split(__ractx.v0, "\n")
}
func (__ractx *_ra9522f219Ctx) _ra9522f219Cond11() bool {
	return len(__ractx.v4) > maxLines
}
func (__ractx *_ra9522f219Ctx) _ra9522f219Step13() {
	__ractx.v4 = __ractx.v4[len(__ractx.v4)-maxLines:]
}
func (__ractx *_ra9522f219Ctx) _ra9522f219Then12() {
	__ractx._ra9522f219Step13()
}
func (__ractx *_ra9522f219Ctx) _ra9522f219If10() {
	if __ractx._ra9522f219Cond11() {
		__ractx._ra9522f219Then12()
	}
}
func (__ractx *_ra9522f219Ctx) _ra9522f219Step14() {
	__ractx.v5 = strings.Join(__ractx.v4, "\n")
}
func (__ractx *_ra9522f219Ctx) _ra9522f219Cond16() bool {
	return len(__ractx.v5) > maxBytes
}
func (__ractx *_ra9522f219Ctx) _ra9522f219Step18() {
	__ractx.v5 = __ractx.v5[len(__ractx.v5)-maxBytes/2:]
}
