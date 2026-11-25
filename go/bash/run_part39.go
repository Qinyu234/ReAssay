package bash

import (
	"fmt"
	"strconv"
	"strings"
)

func (__ractx *_ra5b25dafCtx) _ra5b25dafCaseBody44() {
	{
		__ractx.v13 = *new([]string)
	}
	__ractx._ra5b25dafRange45()
	{
		__ractx.t2, __ractx.t3 = joinLines(__ractx.v13), nil
		panic(_ra5b25dafReturn)
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase57() bool {
	return _ra5b25dafAny(func() bool {
		return __ractx.t19 == "head"
	}, func() bool {
		return __ractx.t19 == "tail"
	})
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCaseBody58() {
	{
		__ractx.t2, __ractx.t3 = joinLines(pickLines(__ractx.v4, __ractx.v1.count, __ractx.v1.tail)), nil
		panic(_ra5b25dafReturn)
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase59() bool {
	return __ractx.t19 == "wc"
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase62() bool {
	return __ractx.t24 == wcLines
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCaseBody63() {
	{
		__ractx.t2, __ractx.t3 = strconv.Itoa(len(__ractx.v4))+"\n", nil
		panic(_ra5b25dafReturn)
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase64() bool {
	return __ractx.t24 == wcWords
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCaseBody65() {
	{
		__ractx.t2, __ractx.t3 = strconv.Itoa(len(strings.Fields(__ractx.v0)))+"\n", nil
		panic(_ra5b25dafReturn)
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase66() bool {
	return __ractx.t24 == wcBytes
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCaseBody67() {
	{
		__ractx.t2, __ractx.t3 = strconv.Itoa(len(__ractx.v0))+"\n", nil
		panic(_ra5b25dafReturn)
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafSwitchDefault68() {
	{
		__ractx.t2, __ractx.t3 = fmt.Sprintf("%d %d %d\n",
			len(__ractx.v4), len(strings.Fields(__ractx.v0)), len(__ractx.v0)), nil
		panic(_ra5b25dafReturn)
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase69() {
	if __ractx._ra5b25dafCase66() {
		__ractx._ra5b25dafCaseBody67()
		return
	} else {
		__ractx._ra5b25dafSwitchDefault68()
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase70() {
	if __ractx._ra5b25dafCase64() {
		__ractx._ra5b25dafCaseBody65()
		return
	} else {
		__ractx._ra5b25dafCase69()
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase71() {
	if __ractx._ra5b25dafCase62() {
		__ractx._ra5b25dafCaseBody63()
		return
	} else {
		__ractx._ra5b25dafCase70()
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafSwitch61() {
	__ractx.t24 = __ractx.v1.wc
	__ractx._ra5b25dafCase71()
}
