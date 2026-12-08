package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func parseBody(t *testing.T, src string) *ast.BlockStmt {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "x.go", "package p\n"+src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			return fn.Body
		}
	}
	t.Fatalf("no function in %q", src)
	return nil
}

func TestCyclomaticComplexity(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want int
	}{
		{"straight line", `func f() {}`, 1},
		{"one if", `func f(a bool) { if a {} }`, 2},
		{"if else", `func f(a bool) { if a {} else {} }`, 2},
		{"if else-if", `func f(a, b bool) { if a {} else if b {} }`, 3},
		{"for", `func f() { for {} }`, 2},
		{"range", `func f(s []int) { for range s {} }`, 2},
		{"switch cases", `func f(n int) {
			switch n { case 1: case 2: }
		}`, 3},
		{"switch default ignored", `func f(n int) {
			switch n { case 1: default: }
		}`, 2},
		{"switch default only", `func f(n int) {
			switch n { default: }
		}`, 1},
		{"type switch", `func f(x any) {
			switch x.(type) { case int: case string: }
		}`, 3},
		{"select comm", `func f(c chan int) {
			select { case <-c: }
		}`, 2},
		{"select default ignored", `func f(c chan int) {
			select { case <-c: default: }
		}`, 2},
		{"logical and", `func f(a, b bool) { _ = a && b }`, 2},
		{"logical or", `func f(a, b bool) { _ = a || b }`, 2},
		{"and three", `func f(a, b, c bool) { _ = a && b && c }`, 3},
		{"mixed", `func f(a, b bool) { _ = a && b || a }`, 3},
		{"nested closure counted", `func f() { g := func(a bool) { if a {} }; _ = g }`, 2},
		{"range with if", `func f(s []int) { for _, v := range s { if v > 0 {} } }`, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CyclomaticComplexity(parseBody(t, tc.src)); got != tc.want {
				t.Fatalf("CC = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestCyclomaticComplexityNilBody(t *testing.T) {

	if got := CyclomaticComplexity(nil); got != 1 {
		t.Fatalf("CC(nil) = %d, want 1", got)
	}
}

func TestCyclomaticComplexityIsAtLeastOne(t *testing.T) {

	if got := CyclomaticComplexity(parseBody(t, `func f() {}`)); got < 1 {
		t.Fatalf("CC = %d, want >= 1", got)
	}
}

func TestCRAPFormula(t *testing.T) {
	cases := []struct {
		cc   int
		cov  float64
		want float64
	}{

		{1, 1.0, 1},
		{10, 1.0, 10},
		{50, 1.0, 50},

		{1, 0.0, 2},
		{10, 0.0, 110},
		{20, 0.0, 420},

		{10, 0.5, 22.5},

		{2, 0.5, 2.5},
	}
	for _, tc := range cases {
		got := CRAP(tc.cc, tc.cov)
		if math.Abs(got-tc.want) > 1e-9 {
			t.Fatalf("CRAP(%d, %.2f) = %v, want %v", tc.cc, tc.cov, got, tc.want)
		}
	}
}

func TestCRAPMonotonicity(t *testing.T) {

	for cc := 1; cc <= 20; cc++ {
		prev := math.Inf(-1)
		for _, cov := range []float64{1.0, 0.9, 0.75, 0.5, 0.25, 0.1, 0.0} {
			got := CRAP(cc, cov)
			if got < prev {
				t.Fatalf("CRAP(%d) is not monotone in coverage: %v after %v", cc, got, prev)
			}
			prev = got
		}
	}
	for _, cov := range []float64{0.0, 0.5, 1.0} {
		prev := math.Inf(-1)
		for cc := 1; cc <= 30; cc++ {
			got := CRAP(cc, cov)
			if got < prev {
				t.Fatalf("CRAP at coverage %.1f is not monotone in CC", cov)
			}
			prev = got
		}
	}
}

func TestCRAPClampsCoverage(t *testing.T) {

	if got, want := CRAP(10, -1), CRAP(10, 0); got != want {
		t.Fatalf("CRAP with coverage -1 = %v, want %v (clamped)", got, want)
	}
	if got, want := CRAP(10, 2), CRAP(10, 1); got != want {
		t.Fatalf("CRAP with coverage 2 = %v, want %v (clamped)", got, want)
	}
}

func TestCRAPThresholdSemantics(t *testing.T) {

	for cc := 3; cc <= 8; cc++ {
		if at := CRAP(cc, 1.0); at > 8 {
			t.Fatalf("CC=%d cannot meet the security threshold even at 100%% coverage (CRAP %.1f)", cc, at)
		}
		if at := CRAP(cc, 0.0); at <= 8 {
			t.Fatalf("CC=%d meets the security threshold at 0%% coverage (CRAP %.1f) -- the gate is not binding", cc, at)
		}
	}
}

const sampleProfile = `mode: atomic
github.com/x/y/a.go:10.1,12.2 3 1
github.com/x/y/a.go:14.1,16.2 2 0
github.com/x/y/a.go:20.1,22.2 1 7
`

func TestParseCoverage(t *testing.T) {
	cov, err := ParseCoverage(strings.NewReader(sampleProfile))
	if err != nil {
		t.Fatalf("ParseCoverage: %v", err)
	}
	blocks := cov["github.com/x/y/a.go"]
	if len(blocks) != 3 {
		t.Fatalf("got %d blocks, want 3", len(blocks))
	}
	if blocks[0].StartLine != 10 || blocks[0].EndLine != 12 || blocks[0].NumStmt != 3 || blocks[0].Count != 1 {
		t.Fatalf("block 0 = %+v", blocks[0])
	}
	if blocks[1].Count != 0 {
		t.Fatalf("block 1 count = %d, want 0", blocks[1].Count)
	}
}

func TestParseCoverageMergesDuplicateBlocks(t *testing.T) {

	profile := `mode: atomic
github.com/x/y/a.go:10.1,12.2 4 0
github.com/x/y/a.go:10.1,12.2 4 6
github.com/x/y/a.go:10.1,12.2 4 0
`
	cov, err := ParseCoverage(strings.NewReader(profile))
	if err != nil {
		t.Fatalf("ParseCoverage: %v", err)
	}
	blocks := cov["github.com/x/y/a.go"]
	if len(blocks) != 1 {
		t.Fatalf("got %d blocks, want 1 after merge", len(blocks))
	}
	if blocks[0].Count != 6 {
		t.Fatalf("merged count = %d, want 6 (max, not first/sum)", blocks[0].Count)
	}

	covered, total, found := FuncCoverage(cov, "github.com/x/y", "a.go", 10, 12)
	if !found || covered != 4 || total != 4 {
		t.Fatalf("FuncCoverage = %d/%d found=%v, want 4/4 true", covered, total, found)
	}
}

func TestParseCoverageRejects(t *testing.T) {
	bad := map[string]string{
		"empty":          "",
		"no mode header": "github.com/x/y/a.go:1.1,2.2 1 1\n",
		"missing fields": "mode: set\ngithub.com/x/y/a.go 1\n",
		"bad position":   "mode: set\ngithub.com/x/y/a.go:abc,2.2 1 1\n",
		"bad stmt count": "mode: set\ngithub.com/x/y/a.go:1.1,2.2 x 1\n",
		"bad hit count":  "mode: set\ngithub.com/x/y/a.go:1.1,2.2 1 x\n",
		"no colon":       "mode: set\ngithub.com/x/y/a.go 1 1\n",
		"no comma":       "mode: set\ngithub.com/x/y/a.go:1.1 1 1\n",
	}
	for name, profile := range bad {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseCoverage(strings.NewReader(profile)); err == nil {
				t.Fatalf("ParseCoverage(%q) = nil error, want error", name)
			}
		})
	}
}

func TestFuncCoverageBoundaries(t *testing.T) {
	cov := Coverage{"p/a.go": {
		{StartLine: 10, NumStmt: 1, Count: 1},
		{StartLine: 20, NumStmt: 2, Count: 1},
		{StartLine: 25, NumStmt: 3, Count: 0},
		{StartLine: 30, NumStmt: 1, Count: 1},
	}}
	covered, total, found := FuncCoverage(cov, "p", "a.go", 20, 25)
	if !found {
		t.Fatal("expected coverage blocks for the 20..25 range")
	}
	if covered != 2 || total != 5 {
		t.Fatalf("got %d/%d, want 2/5 -- blocks outside the body must not count", covered, total)
	}
}

func TestFuncCoverageNoData(t *testing.T) {

	_, _, found := FuncCoverage(Coverage{}, "p", "a.go", 1, 10)
	if found {
		t.Fatal("expected found=false for a file absent from the profile")
	}
}

func TestBuildRowsThresholds(t *testing.T) {
	funcs := []Function{
		{Package: "mod/internal/securepath", File: "a.go", Name: "F", Line: 1, EndLine: 10, CC: 5},
		{Package: "mod/internal/other", File: "b.go", Name: "G", Line: 1, EndLine: 10, CC: 20},
	}
	cov := Coverage{
		"mod/internal/securepath/a.go": {{StartLine: 2, NumStmt: 1, Count: 1}},
		"mod/internal/other/b.go":      {{StartLine: 2, NumStmt: 1, Count: 0}},
	}
	thresholdFor := func(pkg string) float64 {
		if strings.HasSuffix(pkg, "internal/securepath") {
			return 8
		}
		return 30
	}
	rows := BuildRows(funcs, cov, thresholdFor)
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}

	if rows[0].Name != "G" {
		t.Fatalf("rows[0] = %s, want G first (highest CRAP)", rows[0].Name)
	}

	if rows[0].CRAP != 420 || rows[0].Threshold != 30 || !rows[0].OverBudget {
		t.Fatalf("G row = CRAP %.1f threshold %.1f over=%v, want 420 / 30 / true",
			rows[0].CRAP, rows[0].Threshold, rows[0].OverBudget)
	}

	if rows[1].CRAP != 5 || rows[1].Threshold != 8 || rows[1].OverBudget {
		t.Fatalf("F row = CRAP %.1f threshold %.1f over=%v", rows[1].CRAP, rows[1].Threshold, rows[1].OverBudget)
	}
}

func TestBuildRowsFlagsOverBudget(t *testing.T) {
	funcs := []Function{{Package: "mod/internal/securepath", File: "a.go", Name: "F", Line: 1, EndLine: 10, CC: 9}}
	cov := Coverage{"mod/internal/securepath/a.go": {{StartLine: 2, NumStmt: 1, Count: 0}}}
	rows := BuildRows(funcs, cov, func(string) float64 { return 8 })
	if !rows[0].OverBudget {
		t.Fatalf("CC=9 fully uncovered against threshold 8 must be over budget, CRAP=%.2f", rows[0].CRAP)
	}
}

func TestPackageMatches(t *testing.T) {
	const module = "github.com/reassay/reassay"
	cases := []struct {
		pkg      string
		suffixes []string
		want     bool
	}{
		{module + "/internal/hlc", []string{"internal/hlc"}, true},
		{module + "/internal/hlc", []string{"hlc"}, true},
		{module + "/internal/hlcx", []string{"internal/hlc"}, false},
		{module + "/cmd/crap", []string{"internal/hlc"}, false},
		{module, []string{module}, true},
		{module + "/internal/securepath", []string{"internal/hlc", "internal/securepath"}, true},
	}
	for _, tc := range cases {
		if got := packageMatches(tc.pkg, module, tc.suffixes); got != tc.want {
			t.Fatalf("packageMatches(%q, %v) = %v, want %v", tc.pkg, tc.suffixes, got, tc.want)
		}
	}
}

func TestFilterPackages(t *testing.T) {
	const module = "github.com/reassay/reassay"
	funcs := []Function{
		{Package: module + "/internal/hlc", Name: "A"},
		{Package: module + "/internal/securepath", Name: "B"},
		{Package: module + "/internal/fsops", Name: "C"},
	}
	got := filterPackages(funcs, module, []string{"internal/hlc", "internal/securepath"})
	if len(got) != 2 {
		t.Fatalf("filterPackages returned %d functions, want 2: %+v", len(got), got)
	}
	names := map[string]bool{}
	for _, f := range got {
		names[f.Name] = true
	}
	if !names["A"] || !names["B"] || names["C"] {
		t.Fatalf("filterPackages kept the wrong set: %v", names)
	}
}

func TestSplitList(t *testing.T) {
	cases := map[string][]string{
		"":        nil,
		"   ":     nil,
		"a":       {"a"},
		"a,b":     {"a", "b"},
		" a , b ": {"a", "b"},
		"a,,b":    {"a", "b"},
	}
	for in, want := range cases {
		got := splitList(in)
		if len(got) != len(want) {
			t.Fatalf("splitList(%q) = %v, want %v", in, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("splitList(%q) = %v, want %v", in, got, want)
			}
		}
	}
}

func TestModulePath(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module github.com/a/b\n\ngo 1.25.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := ModulePath(dir)
	if err != nil {
		t.Fatalf("ModulePath: %v", err)
	}
	if got != "github.com/a/b" {
		t.Fatalf("ModulePath = %q", got)
	}
}

func TestModulePathMissing(t *testing.T) {
	if _, err := ModulePath(t.TempDir()); err == nil {
		t.Fatal("ModulePath on a dir without go.mod = nil error, want error")
	}
}

func TestModulePathMalformed(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("go 1.25\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ModulePath(dir); err == nil {
		t.Fatal("ModulePath without a module directive = nil error, want error")
	}
}

func TestAnalyzeDir(t *testing.T) {
	dir := t.TempDir()
	must(t, filepath.Join(dir, "go.mod"), "module example.com/m\n")
	must(t, filepath.Join(dir, "p", "x.go"), `package p

func Top(a bool) int {
	if a {
		return 1
	}
	return 2
}

type T struct{}

func (t T) M() {}
func (t *T) P(a, b bool) bool { return a && b }

func noBody()
`)

	must(t, filepath.Join(dir, "p", "x_test.go"), `package p

func TestHelper(a, b, c bool) { if a { if b { if c {} } } }
`)

	must(t, filepath.Join(dir, "p", "testdata", "z.go"), `package z

func Deep(a, b, c, d bool) { if a { if b { if c { if d {} } } } }
`)

	funcs, err := AnalyzeDir(dir, "example.com/m", nil)
	if err != nil {
		t.Fatalf("AnalyzeDir: %v", err)
	}

	byName := map[string]Function{}
	for _, f := range funcs {
		byName[f.Name] = f
	}

	if _, ok := byName["TestHelper"]; ok {
		t.Fatal("_test.go functions must not be analysed")
	}
	if _, ok := byName["Deep"]; ok {
		t.Fatal("testdata must be skipped")
	}

	top, ok := byName["Top"]
	if !ok {
		t.Fatalf("Top missing; found %v", keys(byName))
	}
	if top.CC != 2 {
		t.Fatalf("Top CC = %d, want 2", top.CC)
	}
	if top.Package != "example.com/m/p" {
		t.Fatalf("Top package = %q", top.Package)
	}
	if top.File != "x.go" {
		t.Fatalf("Top file = %q", top.File)
	}

	if m, ok := byName["T.M"]; !ok || m.CC != 1 {
		t.Fatalf("T.M = %+v, want CC 1", m)
	}
	if p, ok := byName["T.P"]; !ok || p.CC != 2 {
		t.Fatalf("T.P = %+v, want CC 2", p)
	}

	if _, ok := byName["noBody"]; ok {
		t.Fatal("bodyless function must be skipped")
	}
}

func TestAnalyzeDirExclude(t *testing.T) {
	dir := t.TempDir()
	must(t, filepath.Join(dir, "go.mod"), "module example.com/m\n")
	must(t, filepath.Join(dir, "p", "keep.go"), "package p\n\nfunc Keep() {}\n")
	must(t, filepath.Join(dir, "p", "skip.go"), "package p\n\nfunc Skip() {}\n")

	exclude := regexp.MustCompile(`skip\.go$`)
	funcs, err := AnalyzeDir(dir, "example.com/m", exclude)
	if err != nil {
		t.Fatalf("AnalyzeDir: %v", err)
	}
	if len(funcs) != 1 || funcs[0].Name != "Keep" {
		t.Fatalf("exclude did not drop skip.go: %+v", funcs)
	}
}

func TestAnalyzeDirSyntaxError(t *testing.T) {
	dir := t.TempDir()
	must(t, filepath.Join(dir, "go.mod"), "module example.com/m\n")
	must(t, filepath.Join(dir, "p", "bad.go"), "package p\n\nfunc Broken( {\n")
	if _, err := AnalyzeDir(dir, "example.com/m", nil); err == nil {
		t.Fatal("AnalyzeDir on unparsable input = nil error, want error")
	}
}

func TestAgainstGocyclo(t *testing.T) {
	gocyclo, err := exec.LookPath("gocyclo")
	if err != nil {
		t.Skip("gocyclo not on PATH")
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}

	out, _ := exec.Command(gocyclo, "-avg", root).CombinedOutput()

	oracle := map[string]int{}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "Average:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		cc, convErr := strconv.Atoi(fields[0])
		if convErr != nil {
			continue
		}
		name := fields[2]

		name = strings.ReplaceAll(name, "(", "")
		name = strings.ReplaceAll(name, ")", "")

		loc := fields[3]
		for i := 0; i < 2; i++ {
			c := strings.LastIndexByte(loc, ':')
			if c < 0 {
				break
			}
			loc = loc[:c]
		}
		rel := filepath.ToSlash(loc)
		if i := strings.Index(rel, "cmd/"); i >= 0 {
			rel = rel[i:]
		} else if i := strings.Index(rel, "internal/"); i >= 0 {
			rel = rel[i:]
		} else {
			rel = filepath.Base(loc)
		}
		oracle[rel+"|"+name] = cc
	}
	if len(oracle) == 0 {
		t.Fatalf("gocyclo produced no parseable output; first line was %q", firstLine(string(out)))
	}

	module, err := ModulePath(root)
	if err != nil {
		t.Fatal(err)
	}
	funcs, err := AnalyzeDir(root, module, nil)
	if err != nil {
		t.Fatal(err)
	}

	compared := 0
	for _, f := range funcs {
		rel := filepath.ToSlash(filepath.Join(strings.TrimPrefix(f.Package, module+"/"), f.File))
		if strings.HasPrefix(rel, "/") {
			rel = strings.TrimPrefix(rel, "/")
		}
		keys := []string{rel + "|" + f.Name, f.File + "|" + f.Name}
		var want int
		var key string
		ok := false
		for _, k := range keys {
			if w, hit := oracle[k]; hit {
				want, key, ok = w, k, true
				break
			}
		}
		if !ok {
			continue
		}
		compared++
		if f.CC != want {
			t.Errorf("%s: our CC=%d, gocyclo CC=%d", key, f.CC, want)
		}
	}
	if compared < 10 {
		t.Fatalf("only compared %d functions against gocyclo; expected the whole module", compared)
	}
	t.Logf("matched gocyclo on %d functions", compared)
}

func firstLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) != "" {
			return l
		}
	}
	return ""
}

func must(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func keys(m map[string]Function) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
