package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reassay/cases"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
func run(args []string, stdout, stderr io.Writer) (result1 int) {
	__ractx := &_ra542f49f1Ctx{v0: args, v1: stdout, v2: stderr}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra542f49f1RecoverReturn(value)
	}()
	defer func() {
		_ra542f49f1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra542f49f1Ctx struct {
	v0     []string
	v1     io.Writer
	v2     io.Writer
	t3     int
	v4     *flag.FlagSet
	v5     *string
	v6     *string
	v7     *bool
	v8     *bool
	v9     *bool
	v10    error
	v11    []cases.Plan
	v12    error
	defers []func()
}

func (__ractx *_ra542f49f1Ctx) _ra542f49f1Step1() {
	__ractx.v4 = flag.NewFlagSet("cases", flag.ContinueOnError)
	__ractx.v4.SetOutput(__ractx.v2)
	__ractx.v5 = __ractx.v4.String("dir", filepath.Join("cases", cases.FixtureDir), "fixture suite directory")
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1Step2() {
	__ractx.v6 = __ractx.v4.String("only", "", "run case ids with this prefix")
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1Step3() {
	__ractx.v7 = __ractx.v4.Bool("json", false, "emit a JSON array")
	__ractx.v8 = __ractx.v4.Bool("validate", false, "validate without running toolchains")
	__ractx.v9 = __ractx.v4.Bool("list", false, "list fixtures without running toolchains")
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1Cond5() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1IfInit6() {
	__ractx.v10 = __ractx.v4.Parse(__ractx.v0)
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1Cond9() bool {
	return errors.Is(__ractx.v10, flag.ErrHelp)
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1Then10() {
	{
		__ractx.t3 = 0
		panic(_ra542f49f1Return)
	}
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1If8() {
	if __ractx._ra542f49f1Cond9() {
		__ractx._ra542f49f1Then10()
	}
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1Then7() {
	__ractx._ra542f49f1If8()
	{
		__ractx.t3 = 2
		panic(_ra542f49f1Return)
	}
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1If4() {
	__ractx._ra542f49f1IfInit6()
	if __ractx._ra542f49f1Cond5() {
		__ractx._ra542f49f1Then7()
	}
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1Cond12() bool {
	return __ractx.v4.NArg() != 0
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1Step14() {
	fmt.Fprintln(__ractx.v2, "cases: unexpected positional arguments")
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1Then13() {
	__ractx._ra542f49f1Step14()
	{
		__ractx.t3 = 2
		panic(_ra542f49f1Return)
	}
}
