package bash

import (
	"reassay/world"
	"strconv"
	"strings"
)

func headTailStep(w *world.World, path string, count uint64, tail bool) (string, []world.Pair, error) {
	bytes, err := w.ReadBytes(path)
	if err != nil {
		return "", nil, err
	}
	lines := splitTextLines(string(bytes))
	picked := pickLines(lines, count, tail)
	if len(picked) == 0 {
		return "", nil, nil
	}
	return strings.Join(picked, "\n") + "\n", nil, nil
}
func pickLines(lines []string, count uint64, tail bool) []string {
	if uint64(len(lines)) <= count {
		return lines
	}
	if tail {
		return lines[uint64(len(lines))-count:]
	}
	return lines[:count]
}
func wcStep(w *world.World, path string, mode wcMode) (result1 string, result2 []world.Pair, result3 error) {
	__ractx := &_rad5693f9Ctx{v0: w, v1: path, v2: mode}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		result3 = __ractx.t5
		_rad5693f9RecoverReturn(value)
	}()
	defer func() {
		_rad5693f9RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rad5693f9Ctx struct {
	v0     *world.World
	v1     string
	v2     wcMode
	t3     string
	t4     []world.Pair
	t5     error
	v6     []byte
	v7     error
	v8     string
	v9     int
	v10    int
	defers []func()
	t12    wcMode
}

func (__ractx *_rad5693f9Ctx) _rad5693f9Step1() {
	__ractx.v6, __ractx.v7 = __ractx.v0.ReadBytes(__ractx.v1)
}
func (__ractx *_rad5693f9Ctx) _rad5693f9Cond3() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rad5693f9Ctx) _rad5693f9Then4() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = "", nil, __ractx.v7
		panic(_rad5693f9Return)
	}
}
func (__ractx *_rad5693f9Ctx) _rad5693f9If2() {
	if __ractx._rad5693f9Cond3() {
		__ractx._rad5693f9Then4()
	}
}
func (__ractx *_rad5693f9Ctx) _rad5693f9Step5() {
	__ractx.v8 = string(__ractx.v6)
}
func (__ractx *_rad5693f9Ctx) _rad5693f9Step6() {
	__ractx.v9 = len(splitTextLines(__ractx.v8))
}
func (__ractx *_rad5693f9Ctx) _rad5693f9Step7() {
	__ractx.v10 = len(strings.Fields(__ractx.v8))
}
func (__ractx *_rad5693f9Ctx) _rad5693f9Case9() bool {
	return __ractx.t12 == wcLines
}
func (__ractx *_rad5693f9Ctx) _rad5693f9CaseBody10() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = strconv.Itoa(__ractx.v9)+"\n", nil, nil
		panic(_rad5693f9Return)
	}
}
func (__ractx *_rad5693f9Ctx) _rad5693f9Case11() bool {
	return __ractx.t12 == wcWords
}
