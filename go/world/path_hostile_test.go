package world

import (
	"errors"
	"testing"
)

func TestHostilePathsAreRejected(t *testing.T) {
	__ractx := &_ra6b7e5c91Ctx{v0: t}
	defer func() {
		value := recover()
		_ra6b7e5c91RecoverReturn(value)
	}()
	defer func() {
		_ra6b7e5c91RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra6b7e5c91Ctx struct {
	v0 *testing.T
	v1 *World
	v2 []struct {
		name string
		why  string
	}
	v3 struct {
		name string
		why  string
	}
	v4     []string
	v5     error
	defers []func()
	t7     []struct {
		name string
		why  string
	}
}

func (__ractx *_ra6b7e5c91Ctx) _ra6b7e5c91Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2 = []struct {
		name string
		why  string
	}{{`a:b`, "NTFS alternate data stream"}, {`a.txt:stream`,
		"NTFS alternate data stream"}, {`dir/a.txt:$DATA`,
		"NTFS alternate data stream"}, {`tail.`,
		"trailing dot is stripped by Windows"}, {`tail `,
		"trailing space is stripped by Windows"}, {`dir/tail.`,
		"trailing dot in a parent segment"}, {`PROGRA~1`, "8.3 short name"},
		{`file~1.txt`, "8.3 short name with extension"}, {`~1`,
			"8.3 short name with empty stem"}, {`a~12.b`,
			"8.3 short name after Greedy prefix"}, {"nul\x00byte",
			"NUL byte"}, {"line\nbreak", "control character"}, {"tab\there",
			"control character"}, {"del\x7fbyte", "DEL control character"},
		{".env", "dot path is outside the world"}, {`a/.git/config`,
			"dot path is outside the world"}, {`a/../b`, "parent traversal"},
		{`a//b`, "empty segment aliases a/b under a different chain key"},
		{`a/`, "trailing slash aliases a under a different chain key"},
		{`a//`, "empty trailing segments"}, {`a///b`, "empty segments"},
		{`/abs.txt`, "absolute path"}, {`C:/abs.txt`, "drive-qualified path"},
		{`C:relative.txt`, "drive-relative path"}, {`\\?\C:\abs.txt`,
			"Win32 device namespace"}, {`a\\b`, "backslash separator"},
		{"bad\xffutf8", "invalid UTF-8 folds to U+FFFD on Windows"},
		{`CON`, "reserved device name"}, {`con.txt`,
			"reserved device name with extension"}, {`CONIN$`,
			"console device name"}, {`dir/CONOUT$.log`, "console device name with extension"}}
}
func (__ractx *_ra6b7e5c91Ctx) _ra6b7e5c91RangeValue3() {
	__ractx.t7 = __ractx.v2
}
func (__ractx *_ra6b7e5c91Ctx) _ra6b7e5c91Step5() {
	__ractx.v0.Run(__ractx.v3.name, func(t *testing.T) {
		if err := __ractx.v1.WriteBytes(__ractx.v3.name, []byte("pwn")); !errors.Is(err, ErrInvalidPath) {
			t.Fatalf("WriteBytes(%q) = %v, want ErrInvalidPath (%s)", __ractx.v3.name, err, __ractx.v3.why)
		}
	})
}
func (__ractx *_ra6b7e5c91Ctx) _ra6b7e5c91Loop4() {
	__ractx._ra6b7e5c91Step5()
}
func (__ractx *_ra6b7e5c91Ctx) _ra6b7e5c91Range2() {
	__ractx._ra6b7e5c91RangeValue3()
	for _, __ractx.v3 = range __ractx.t7 {
		if _ra6b7e5c91RunLoop(1, func() {
			__ractx._ra6b7e5c91Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra6b7e5c91Ctx) _ra6b7e5c91Step6() {
	__ractx.v4, __ractx.v5 = __ractx.v1.List()
}
func (__ractx *_ra6b7e5c91Ctx) _ra6b7e5c91Cond8() bool {
	return __ractx.v5 != nil
}
