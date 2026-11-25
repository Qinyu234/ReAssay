package bash

import (
	"errors"
	"strings"
)

type sedKind int

const (
	sedSubst sedKind = iota
	sedDelete
	sedChange
	sedAppend
	sedInsert
)

type sedOp struct {
	kind        sedKind
	from        uint64
	to          uint64
	addressed   bool
	pattern     string
	replacement string
	global      bool
	text        string
}

var (
	errSedAddress     = errors.New("sed address must be a line number")
	errSedBadLine     = errors.New("bad line number")
	errSedZeroLine    = errors.New("line 0 is not a line (lines are 1-based)")
	errSedRangeSecond = errors.New("range needs a second line number, e.g. 2,4d")
	errSedRangeBack   = errors.New("range must not run backwards")
	errSedUnsupported = errors.New("only d, c, a and i are supported after an address")
	errSedSep         = errors.New("s needs a separator, e.g. s/a/b/")
	errSedParts       = errors.New("s needs pattern and replacement")
	errSedFlag        = errors.New("only the g flag is supported")
)

func parseSed(script string) (result1 sedOp, result2 error) {
	__ractx := &_ra1e098199Ctx{v0: script}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra1e098199RecoverReturn(value)
	}()
	defer func() {
		_ra1e098199RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra1e098199Ctx struct {
	v0     string
	t1     sedOp
	t2     error
	v3     int
	v4     uint64
	v5     error
	v6     string
	v7     uint64
	v8     int
	v9     byte
	v10    string
	v11    sedOp
	v12    error
	defers []func()
	t14    byte
}

func (__ractx *_ra1e098199Ctx) _ra1e098199Step1() {
	__ractx.v0 = strings.TrimSpace(__ractx.v0)
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Cond3() bool {
	return strings.HasPrefix(__ractx.v0, "s")
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Then4() {
	{
		__ractx.t1, __ractx.t2 = parseSubstitution(__ractx.v0[1:])
		panic(_ra1e098199Return)
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199If2() {
	if __ractx._ra1e098199Cond3() {
		__ractx._ra1e098199Then4()
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Step5() {
	__ractx.v3 = 0
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Cond7() bool {
	return _raAll(func() bool {
		return __ractx.v3 < len(__ractx.v0)
	}, func() bool {
		return __ractx.v0[__ractx.v3] >= '0'
	}, func() bool {
		return __ractx.v0[__ractx.v3] <= '9'
	})
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Step9() {
	__ractx.v3++
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Loop8() {
	__ractx._ra1e098199Step9()
}
