package main

import (
	"flag"
	"fmt"
	"os"
	"reassay/store"
)

func main() {
	__ractx := &_ra38fd3808Ctx{}
	defer func() {
		value := recover()
		_ra38fd3808RecoverReturn(value)
	}()
	defer func() {
		_ra38fd3808RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra38fd3808Ctx struct {
	v0     *string
	v1     *string
	v2     *store.Store
	v3     error
	v4     *store.Session
	v5     error
	v6     error
	v7     []*store.Session
	v8     *store.Session
	v9     error
	defers []func()
}

func (__ractx *_ra38fd3808Ctx) _ra38fd3808Step1() {
	__ractx.v0 = flag.String("db", "", "database file path; defaults to REASSAY_DB, then ~/.reassay/reassay.db")
	__ractx.v1 = flag.String("export", "", "dump this session as JSONL to stdout")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: msglog [-db file] [session]")
		fmt.Fprintln(os.Stderr, "       msglog [-db file] -export session")
		flag.PrintDefaults()
	}
	flag.Parse()
	__ractx.v2, __ractx.v3 = store.Open(firstNonEmpty(*__ractx.v0, os.Getenv("REASSAY_DB")))
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Step5() {
	fail(__ractx.v3.Error())
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Then4() {
	__ractx._ra38fd3808Step5()
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808If2() {
	if __ractx._ra38fd3808Cond3() {
		__ractx._ra38fd3808Then4()
	}
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Cond7() bool {
	return *__ractx.v1 != ""
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Cond10() bool {
	return flag.NArg() > 0
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Step12() {
	fail("-export takes the session name as its argument; do not pass " + "positional arguments too")
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Then11() {
	__ractx._ra38fd3808Step12()
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808If9() {
	if __ractx._ra38fd3808Cond10() {
		__ractx._ra38fd3808Then11()
	}
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Step13() {
	__ractx.v4, __ractx.v5 = __ractx.v2.Load(*__ractx.v1)
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Cond15() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Step17() {
	fail(__ractx.v5.Error())
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Then16() {
	__ractx._ra38fd3808Step17()
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808If14() {
	if __ractx._ra38fd3808Cond15() {
		__ractx._ra38fd3808Then16()
	}
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Cond19() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808IfInit20() {
	__ractx.v6 = writeJSONL(os.Stdout, __ractx.v4)
}
