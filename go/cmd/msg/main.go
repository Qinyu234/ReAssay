package main

import (
	"flag"
	"os"
	"reassay/store"
	"strings"
)

type msgOptions struct {
	provider    string
	model       string
	system      string
	maxTokens   int
	temperature float64
	stream      bool
	raw         bool
	tools       bool
	owner       string
	project     string
	db          string
}

func main() {
	__ractx := &_ra88dd2ea2Ctx{}
	defer func() {
		value := recover()
		_ra88dd2ea2RecoverReturn(value)
	}()
	defer func() {
		_ra88dd2ea2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra88dd2ea2Ctx struct {
	v0     msgOptions
	v1     string
	v2     error
	v3     string
	v4     *store.Store
	v5     *store.Session
	v6     error
	defers []func()
}

func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Step1() {
	__ractx.v0 = parseOptions()
	loadDotEnv()
	__ractx.v0.provider = firstNonEmpty(__ractx.v0.provider, os.Getenv("LLM_PROVIDER"), "openai")
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Step2() {
	__ractx.v0.model = firstNonEmpty(__ractx.v0.model, os.Getenv("LLM_MODEL"))
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Cond4() bool {
	return __ractx.v0.model == ""
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Step6() {
	fail("must pass -model, or set LLM_MODEL in .env")
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Then5() {
	__ractx._ra88dd2ea2Step6()
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2If3() {
	if __ractx._ra88dd2ea2Cond4() {
		__ractx._ra88dd2ea2Then5()
	}
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Step7() {
	__ractx.v1, __ractx.v2 = gatherInput(flag.Args())
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Cond9() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Step11() {
	fail(__ractx.v2.Error())
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Then10() {
	__ractx._ra88dd2ea2Step11()
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2If8() {
	if __ractx._ra88dd2ea2Cond9() {
		__ractx._ra88dd2ea2Then10()
	}
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Step12() {
	__ractx.v1 = strings.TrimSpace(__ractx.v1)
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Cond14() bool {
	return __ractx.v1 == ""
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Step16() {
	fail("no message content")
}
func (__ractx *_ra88dd2ea2Ctx) _ra88dd2ea2Then15() {
	__ractx._ra88dd2ea2Step16()
}
