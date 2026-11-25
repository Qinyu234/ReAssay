package bash

import (
	"errors"
	"reassay/world"
	"strings"
)

var ErrNotExist = errors.New("No such file or directory")

type Layer int

const (
	LayerRoot Layer = iota
	LayerAccount
	LayerTree
)

type Mount struct {
	Owner   string
	Project string
}

func (m Mount) Valid() bool {
	return world.ValidSegment(m.Owner) && world.ValidSegment(m.Project)
}
func (m Mount) Path() string {
	return "/" + m.Owner + "/" + m.Project
}
func (m Mount) Start() string {
	return m.Path()
}
func (m Mount) Resolve(cwd, arg string) (result1 string) {
	__ractx := &_ra359fea94Ctx{v0: m, v1: cwd, v2: arg}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra359fea94RecoverReturn(value)
	}()
	defer func() {
		_ra359fea94RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra359fea94Ctx struct {
	v0     Mount
	v1     string
	v2     string
	t3     string
	v4     string
	v5     string
	v6     []string
	v7     string
	defers []func()
	t9     []string
	t10    string
}

func (__ractx *_ra359fea94Ctx) _ra359fea94Cond2() bool {
	return __ractx.v2 == ""
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Cond5() bool {
	return __ractx.v1 == ""
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Then6() {
	{
		__ractx.t3 = "/"
		panic(_ra359fea94Return)
	}
}
func (__ractx *_ra359fea94Ctx) _ra359fea94If4() {
	if __ractx._ra359fea94Cond5() {
		__ractx._ra359fea94Then6()
	}
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Then3() {
	__ractx._ra359fea94If4()
	{
		__ractx.t3 = __ractx.v1
		panic(_ra359fea94Return)
	}
}
func (__ractx *_ra359fea94Ctx) _ra359fea94If1() {
	if __ractx._ra359fea94Cond2() {
		__ractx._ra359fea94Then3()
	}
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Step7() {
	__ractx.v4 = __ractx.v2
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Cond9() bool {
	return !strings.HasPrefix(__ractx.v4, "/")
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Step11() {
	__ractx.v5 = __ractx.v1
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Cond13() bool {
	return __ractx.v5 == ""
}
