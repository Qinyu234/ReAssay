package main

import (
	"io"
	"os"
	"reassay/store"
	"strings"
)

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
func appendSystem(system, block string) string {
	if block == "" {
		return system
	}
	if system == "" {
		return block
	}
	return system + "\n\n" + block
}
func withTodo(system string, session *store.Session) string {
	items, ok := session.LastTodo()
	if !ok {
		return system
	}
	return appendSystem(system, "Current list:\n"+store.RenderTodo(items))
}
func gatherInput(args []string) (result1 string, result2 error) {
	__ractx := &_raad177f23Ctx{v0: args}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_raad177f23RecoverReturn(value)
	}()
	defer func() {
		_raad177f23RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raad177f23Ctx struct {
	v0     []string
	t1     string
	t2     error
	v3     []byte
	v4     error
	v5     []byte
	v6     error
	v7     []byte
	v8     error
	defers []func()
}

func (__ractx *_raad177f23Ctx) _raad177f23Case2() bool {
	return len(__ractx.v0) == 0
}
func (__ractx *_raad177f23Ctx) _raad177f23Step4() {
	__ractx.v3, __ractx.v4 = io.ReadAll(os.Stdin)
}
func (__ractx *_raad177f23Ctx) _raad177f23CaseBody3() {
	__ractx._raad177f23Step4()
	{
		__ractx.t1, __ractx.t2 = string(__ractx.v3), __ractx.v4
		panic(_raad177f23Return)
	}
}
func (__ractx *_raad177f23Ctx) _raad177f23Case5() bool {
	return len(__ractx.v0) == 1 && __ractx.v0[0] == "-"
}
func (__ractx *_raad177f23Ctx) _raad177f23Step7() {
	__ractx.v5, __ractx.v6 = io.ReadAll(os.Stdin)
}
func (__ractx *_raad177f23Ctx) _raad177f23CaseBody6() {
	__ractx._raad177f23Step7()
	{
		__ractx.t1, __ractx.t2 = string(__ractx.v5), __ractx.v6
		panic(_raad177f23Return)
	}
}
func (__ractx *_raad177f23Ctx) _raad177f23Case8() bool {
	return len(__ractx.v0) == 1 && isFile(__ractx.v0[0])
}
func (__ractx *_raad177f23Ctx) _raad177f23Step10() {
	__ractx.v7, __ractx.v8 = os.ReadFile(__ractx.v0[0])
}
func (__ractx *_raad177f23Ctx) _raad177f23CaseBody9() {
	__ractx._raad177f23Step10()
	{
		__ractx.t1, __ractx.t2 = string(__ractx.v7), __ractx.v8
		panic(_raad177f23Return)
	}
}
func (__ractx *_raad177f23Ctx) _raad177f23SwitchDefault11() {
	{
		__ractx.t1, __ractx.t2 = strings.Join(__ractx.v0, " "), nil
		panic(_raad177f23Return)
	}
}
