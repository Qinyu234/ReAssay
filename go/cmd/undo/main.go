package main

import (
	"flag"
	"fmt"
	"os"
	"reassay/world"
)

func main() {
	dir := flag.String("dir", ".", "world root directory")
	count := flag.Int("n", 1, "undo the last N commands")
	list := flag.Bool("list", false, "only list the command chain, do not undo")
	group := flag.String("g", "", "only undo this group at the chain tail (group number)")
	last := flag.Bool("last", false, "only undo the group at the chain tail")
	flag.Parse()
	if err := run(*dir, *count, *list, *group, *last); err != nil {
		fmt.Fprintln(os.Stderr, "undo:", err)
		os.Exit(1)
	}
}
func run(dir string, count int, list bool, group string, last bool) (result1 error) {
	__ractx := &_rafdb3cfb8Ctx{v0: dir, v1: count, v2: list, v3: group, v4: last}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		_rafdb3cfb8RecoverReturn(value)
	}()
	defer func() {
		_rafdb3cfb8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rafdb3cfb8Ctx struct {
	v0     string
	v1     int
	v2     bool
	v3     string
	v4     bool
	t5     error
	v6     *world.World
	v7     error
	v8     *world.Chain
	v9     []world.Record
	v10    world.Record
	v11    string
	v12    string
	v13    bool
	v14    error
	v15    bool
	v16    string
	v17    []world.Record
	v18    int
	v19    int
	v20    int
	v21    error
	v22    int64
	v23    world.Record
	v24    world.Record
	defers []func()
	t26    []world.Record
	t27    []world.Record
}

func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond2() bool {
	return __ractx.v3 != "" && __ractx.v4
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Then3() {
	{
		__ractx.t5 = fmt.Errorf("only one of -g and -last may be given")
		panic(_rafdb3cfb8Return)
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8If1() {
	if __ractx._rafdb3cfb8Cond2() {
		__ractx._rafdb3cfb8Then3()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Step4() {
	__ractx.v6, __ractx.v7 = world.Open(__ractx.v0)
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond6() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Then7() {
	{
		__ractx.t5 = __ractx.v7
		panic(_rafdb3cfb8Return)
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8If5() {
	if __ractx._rafdb3cfb8Cond6() {
		__ractx._rafdb3cfb8Then7()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Step8() {
	__ractx.v8, __ractx.v7 = world.OpenChain(__ractx.v6.State())
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond10() bool {
	return __ractx.v7 != nil
}
