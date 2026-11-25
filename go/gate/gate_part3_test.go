package gate

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type gateFailArgs struct {
	t        *testing.T
	file     string
	line     int
	expected string
	actual   string
	fix      string
}

func gateFail(args gateFailArgs) {
	args.t.
		Helper()
	loc := args.file
	if args.line > 0 {
		loc = fmt.Sprintf("%s:%d", args.file, args.line)
	}
	args.t.
		Errorf("\nfile: %s\nexpected: %s\nactual: %s\nhow to fix: %s", loc, args.expected, args.actual, args.fix)
}
func walkRepo(t *testing.T, root string, fn func(path string)) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		return (&reassayLit2aba0b90Capture{v0: root, v1: fn, v2: path, v3: d, v4: err}).reassayLit2aba0b90(path, d, err)
	},
	)
	if err != nil {
		t.Fatalf("cannot walk the repository: %v", err)
	}
}
func eachLine(text string, fn func(lineNo int, line string)) {
	for i, line := range strings.Split(text, "\n") {
		fn(i+1, strings.TrimSuffix(line, "\r"))
	}
}
func Test01CoreDocsExist(t *testing.T) {
	__ractx := &_ra612cee1aCtx{v0: t}
	defer func() {
		value := recover()
		_ra612cee1aRecoverReturn(value)
	}()
	defer func() {
		_ra612cee1aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra612cee1aCtx struct {
	v0     *testing.T
	v1     string
	v2     []string
	v3     string
	v4     string
	v5     os.FileInfo
	v6     error
	defers []func()
	t8     []string
}

func (__ractx *_ra612cee1aCtx) _ra612cee1aStep1() {
	__ractx.v1 = repoRoot(__ractx.v0)
}
func (__ractx *_ra612cee1aCtx) _ra612cee1aStep2() {
	__ractx.v2 = []string{"README_zh.md", "docs/ARCHITECTURE.md",
		"docs/CONTRACTS.md", "docs/OBSERVABILITY_AND_EVALUATION.md"}
}
func (__ractx *_ra612cee1aCtx) _ra612cee1aRangeValue4() {
	__ractx.t8 = __ractx.v2
}
func (__ractx *_ra612cee1aCtx) _ra612cee1aStep6() {
	__ractx.v4 = filepath.Join(__ractx.v1, filepath.FromSlash(__ractx.v3))
}
func (__ractx *_ra612cee1aCtx) _ra612cee1aStep7() {
	__ractx.v5, __ractx.v6 = os.Stat(__ractx.v4)
}
func (__ractx *_ra612cee1aCtx) _ra612cee1aCond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra612cee1aCtx) _ra612cee1aStep11() {
	gateFail(gateFailArgs{t: __ractx.v0, file: __ractx.v3, line: 0,
		expected: "file exists", actual: "missing or unreadable: " + __ractx.v6.Error(),
		fix: "ensure the core architecture documentation files and README_zh.md exist"})
}
func (__ractx *_ra612cee1aCtx) _ra612cee1aThen10() {
	__ractx._ra612cee1aStep11()
	panic(_ra612cee1aLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra612cee1aCtx) _ra612cee1aIf8() {
	if __ractx._ra612cee1aCond9() {
		__ractx._ra612cee1aThen10()
	}
}
func (__ractx *_ra612cee1aCtx) _ra612cee1aCond13() bool {
	return __ractx.v5.IsDir()
}
