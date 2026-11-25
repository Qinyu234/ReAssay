package auth

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"strings"
	"testing"
)

func mustGrant(t *testing.T, opts Options) Rights {
	t.Helper()
	got, err := Grant(opts)
	if err != nil {
		t.Fatalf("Grant(%+v) failed unexpectedly: %v", opts, err)
	}
	return got
}

func mustAttenuate(t *testing.T, parent, child Rights) Rights {
	t.Helper()
	got, err := Attenuate(parent, child)
	if err != nil {
		t.Fatalf("Attenuate failed unexpectedly: %v", err)
	}
	return got
}

func writeSet(t *testing.T, patterns ...string) Rights {
	t.Helper()
	return mustAttenuate(t,
		Rights{write: []string{"**"}, maxBytes: 1 << 20},
		Rights{write: patterns, maxBytes: 1 << 20},
	)
}

func readSet(t *testing.T, patterns ...string) Rights {
	t.Helper()
	return mustAttenuate(t,
		Rights{read: []string{"**"}},
		Rights{read: patterns},
	)
}

func assertDenied(t *testing.T, err error, what string, args ...any) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected a denial, but it was allowed", fmt.Sprintf(what, args...))
	}
}

func assertAllowed(t *testing.T, err error, what string, args ...any) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: expected to be allowed, but was denied: %v", fmt.Sprintf(what, args...), err)
	}
}

func TestA1SelfWithin(t *testing.T) {
	cases := []struct {
		name  string
		right Rights
	}{
		{"zero value", Rights{}},
		{"read only", Rights{read: []string{"src/**"}}},
		{"write and budget only", Rights{write: []string{"*.txt"}, maxBytes: 10}},
		{"exec and budget only", Rights{exec: []string{"git"}, maxAtoms: 1}},
		{"network only", Rights{net: true}},
		{"unlimited budget", Rights{maxBytes: -1, maxAtoms: -1}},
		{"all fields from Grant", mustGrant(t, Options{
			Read:     []string{"src/*.go", "spec/**"},
			Write:    []string{"out/**"},
			Exec:     []string{"go", "git"},
			Net:      true,
			MaxBytes: 100,
			MaxAtoms: 5,
		})},
		{"malformed pattern literal", Rights{read: []string{"../etc"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.right.Within(tc.right); err != nil {
				t.Fatalf("r.Within(r) must be nil, got: %v", err)
			}
		})
	}
}

func TestA2Transitive(t *testing.T) {
	user := mustGrant(t, Options{
		Read:     []string{"**"},
		Write:    []string{"**"},
		Exec:     []string{"go", "git", "rm"},
		Net:      true,
		MaxBytes: -1,
		MaxAtoms: -1,
	})
	session := mustAttenuate(t, user, mustGrant(t, Options{
		Read:     []string{"src/**"},
		Write:    []string{"src/**"},
		Exec:     []string{"go"},
		Net:      true,
		MaxBytes: 4096,
		MaxAtoms: 100,
	}))
	atom := mustAttenuate(t, session, mustGrant(t, Options{
		Read:     []string{"src/a/*.go"},
		Write:    []string{"src/a/**"},
		Exec:     []string{"go"},
		Net:      false,
		MaxBytes: 64,
		MaxAtoms: 1,
	}))

	if err := session.Within(user); err != nil {
		t.Fatalf("session ⊆ user: %v", err)
	}
	if err := atom.Within(session); err != nil {
		t.Fatalf("atom ⊆ session: %v", err)
	}
	if err := atom.Within(user); err != nil {
		t.Fatalf("transitivity failed: atom ⊆ user should hold, got: %v", err)
	}

	a := Rights{read: []string{"a/b/c"}}
	b := Rights{read: []string{"a/**"}}
	c := Rights{read: []string{"**"}}
	if err := a.Within(b); err != nil {
		t.Fatalf("a ⊆ b: %v", err)
	}
	if err := b.Within(c); err != nil {
		t.Fatalf("b ⊆ c: %v", err)
	}
	if err := a.Within(c); err != nil {
		t.Fatalf("transitivity failed: a ⊆ c, got: %v", err)
	}

	unlimited := mustGrant(t, Options{Read: []string{"**"}, MaxBytes: -1, MaxAtoms: -1})
	finite := mustAttenuate(t, unlimited, mustGrant(t, Options{Read: []string{"**"}, MaxBytes: 100, MaxAtoms: 10}))
	tiny := mustAttenuate(t, finite, mustGrant(t, Options{Read: []string{"**"}, MaxBytes: 1, MaxAtoms: 1}))
	if err := tiny.Within(unlimited); err != nil {
		t.Fatalf("transitivity failed: tiny ⊆ unlimited, got: %v", err)
	}

	wide := Rights{read: []string{"**"}, maxBytes: 1}
	narrow := Rights{read: []string{"src/**"}}
	if err := narrow.Within(wide); err != nil {
		t.Fatalf("narrow ⊆ wide: %v", err)
	}
	if err := wide.Within(narrow); err == nil {
		t.Fatal("wide ⊆ narrow must not hold")
	}
}

func TestA3EmptySet(t *testing.T) {
	empty := Rights{}

	parents := []Rights{
		{},
		{read: []string{"**"}},
		{write: []string{"**"}, maxBytes: 1},
		{exec: []string{"git"}, maxAtoms: 1},
		{net: true},
		{maxBytes: -1, maxAtoms: -1},
		{read: []string{"a/**"}, write: []string{"b/**"}, exec: []string{"go"}, net: true, maxBytes: 9, maxAtoms: 2},
	}
	for i, parent := range parents {
		if err := empty.Within(parent); err != nil {
			t.Fatalf("parent[%d]: empty Rights must be ⊆ any Rights, got: %v", i, err)
		}
	}

	nonEmpty := []struct {
		name  string
		right Rights
	}{
		{"one extra read", Rights{read: []string{"a"}}},
		{"one extra write", Rights{write: []string{"a"}}},
		{"one extra exec", Rights{exec: []string{"git"}}},
		{"network true", Rights{net: true}},
		{"write budget present", Rights{maxBytes: 1}},
		{"atom budget present", Rights{maxAtoms: 1}},
		{"write budget unlimited", Rights{maxBytes: -1}},
		{"atom budget unlimited", Rights{maxAtoms: -1}},
		{"invalid negative budget", Rights{maxBytes: -2}},
		{"invalid negative atom budget", Rights{maxAtoms: -2}},
	}
	for _, tc := range nonEmpty {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.right.Within(empty); err == nil {
				t.Fatalf("%+v must not be ⊆ empty Rights", tc.right)
			}
		})
	}
}

func TestA4CannotWiden(t *testing.T) {
	parent := Rights{
		read:     []string{"src/**"},
		write:    []string{"out/**"},
		exec:     []string{"git"},
		net:      false,
		maxBytes: 100,
		maxAtoms: 10,
	}

	assertWidening := func(t *testing.T, child Rights, wantInError string) {
		t.Helper()
		got, err := Attenuate(parent, child)
		if err == nil {
			t.Fatalf("Attenuate should reject widening, but returned %+v", got)
		}
		if !reflect.DeepEqual(got, Rights{}) {
			t.Fatalf("on failure it must return zero-value rights, got %+v", got)
		}
		if !strings.Contains(err.Error(), wantInError) {
			t.Fatalf("error should mention the difference at %q, got: %v", wantInError, err)
		}
		if err := child.Within(parent); err == nil {
			t.Fatal("Within and Attenuate must agree")
		}
	}

	t.Run("one extra Read", func(t *testing.T) {
		child := parent
		child.read = append(append([]string{}, parent.read...), "etc/**")
		assertWidening(t, child, "read path pattern")
	})
	t.Run("one extra Write", func(t *testing.T) {
		child := parent
		child.write = append(append([]string{}, parent.write...), "etc/**")
		assertWidening(t, child, "write path pattern")
	})
	t.Run("one extra Exec", func(t *testing.T) {
		child := parent
		child.exec = append(append([]string{}, parent.exec...), "rm")
		assertWidening(t, child, "executable list")
	})
	t.Run("Net from false to true", func(t *testing.T) {
		child := parent
		child.net = true
		assertWidening(t, child, "network egress")
	})
	t.Run("MaxBytes grows", func(t *testing.T) {
		child := parent
		child.maxBytes = parent.maxBytes + 1
		assertWidening(t, child, "write budget")
	})
	t.Run("MaxAtoms grows", func(t *testing.T) {
		child := parent
		child.maxAtoms = parent.maxAtoms + 1
		assertWidening(t, child, "atom limit")
	})

	t.Run("MaxBytes from finite to unlimited", func(t *testing.T) {
		child := parent
		child.maxBytes = unlimitedBudget
		assertWidening(t, child, "unlimited")
	})
	t.Run("MaxAtoms from finite to unlimited", func(t *testing.T) {
		child := parent
		child.maxAtoms = unlimitedBudget
		assertWidening(t, child, "unlimited")
	})
}

func TestA5ZeroValueDeniesEverything(t *testing.T) {
	var zero Rights
	assertDenied(t, zero.AllowsRead("a.txt"), "zero value reading a.txt")
	assertDenied(t, zero.AllowsWrite("a.txt"), "zero value writing a.txt")
	assertDenied(t, zero.AllowsExec("git"), "zero value executing git")

	partial := []Rights{
		{net: true},
		{maxBytes: 100, maxAtoms: 100},
		{net: true, maxBytes: 100, maxAtoms: 100},
		{maxBytes: -1, maxAtoms: -1},
	}
	for i, r := range partial {
		assertDenied(t, r.AllowsRead("a"), "partial[%d] read", i)
		assertDenied(t, r.AllowsWrite("a"), "partial[%d] write", i)
		assertDenied(t, r.AllowsExec("git"), "partial[%d] exec", i)
	}
}

func TestA5ExportedSurfaceMinimal(t *testing.T) {
	found := map[string]bool{}
	rightsFields := map[string]bool{}
	optionsFields := map[string]bool{}

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read package directory: %v", err)
	}
	fset := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !ast.IsExported(d.Name.Name) {
					continue
				}
				if d.Recv == nil {
					found["func "+d.Name.Name] = true
					continue
				}
				receiver := receiverTypeName(d.Recv)
				found["method "+receiver+"."+d.Name.Name] = true
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if !ast.IsExported(s.Name.Name) {
							continue
						}
						found["type "+s.Name.Name] = true
						structType, ok := s.Type.(*ast.StructType)
						if !ok {
							continue
						}
						for _, field := range structType.Fields.List {
							for _, ident := range field.Names {
								switch s.Name.Name {
								case "Rights":
									rightsFields[ident.Name] = true
									if ast.IsExported(ident.Name) {
										t.Errorf("field %s of Rights must be unexported", ident.Name)
									}
								case "Options":
									optionsFields[ident.Name] = true
									if !ast.IsExported(ident.Name) {
										t.Errorf("field %s of Options should be exported so users can construct grants", ident.Name)
									}
								}
							}
						}
					case *ast.ValueSpec:
						for _, ident := range s.Names {
							if ast.IsExported(ident.Name) {
								found["value "+ident.Name] = true
							}
						}
					}
				}
			}
		}
	}

	want := map[string]bool{
		"type Rights":               true,
		"type Options":              true,
		"func Attenuate":            true,
		"func Grant":                true,
		"method Rights.Within":      true,
		"method Rights.AllowsRead":  true,
		"method Rights.AllowsWrite": true,
		"method Rights.AllowsExec":  true,
		"method Rights.MaxBytes":    true,
		"method Rights.MaxAtoms":    true,
	}
	for name := range found {
		if !want[name] {
			t.Errorf("exported API outside the spec: %s", name)
		}
	}
	for name := range want {
		if !found[name] {
			t.Errorf("missing exported API: %s", name)
		}
	}

	wantRightsFields := map[string]bool{
		"read": true, "write": true, "exec": true,
		"net": true, "maxBytes": true, "maxAtoms": true,
	}
	for name := range rightsFields {
		if !wantRightsFields[name] {
			t.Errorf("field outside the spec on Rights: %s", name)
		}
	}
	for name := range wantRightsFields {
		if !rightsFields[name] {
			t.Errorf("missing field on Rights: %s", name)
		}
	}

	wantOptionsFields := map[string]bool{
		"Read": true, "Write": true, "Exec": true,
		"Net": true, "MaxBytes": true, "MaxAtoms": true,
	}
	for name := range optionsFields {
		if !wantOptionsFields[name] {
			t.Errorf("field outside the spec on Options: %s", name)
		}
	}
	for name := range wantOptionsFields {
		if !optionsFields[name] {
			t.Errorf("missing field on Options: %s", name)
		}
	}

	if got := reflect.TypeOf(Rights{}).NumMethod(); got != 6 {
		t.Errorf("Rights should have 6 exported methods, got %d", got)
	}
	typ := reflect.TypeOf(Rights{})
	if typ.NumField() != len(wantRightsFields) {
		t.Errorf("Rights should have %d fields, got %d", len(wantRightsFields), typ.NumField())
	}
	for i := 0; i < typ.NumField(); i++ {
		if typ.Field(i).PkgPath == "" {
			t.Errorf("field %s of Rights is exported", typ.Field(i).Name)
		}
	}
}

func receiverTypeName(expr *ast.FieldList) string {
	if expr == nil || len(expr.List) == 0 {
		return ""
	}
	typ := expr.List[0].Type
	if star, ok := typ.(*ast.StarExpr); ok {
		typ = star.X
	}
	if ident, ok := typ.(*ast.Ident); ok {
		return ident.Name
	}
	return ""
}

func TestA6ConservativeMatching(t *testing.T) {
	t.Run("src/** rejects parent traversal", func(t *testing.T) {
		r := writeSet(t, "src/**")
		assertDenied(t, r.AllowsWrite("src/../../etc/passwd"), "src/** write src/../../etc/passwd")
		assertDenied(t, r.AllowsWrite("src/../etc/passwd"), "src/** write src/../etc/passwd")
	})
	t.Run("src/** rejects the directory itself", func(t *testing.T) {
		r := writeSet(t, "src/**")
		assertDenied(t, r.AllowsWrite("src"), "src/** write src")
		assertDenied(t, r.AllowsWrite("src/"), "src/** writes src/ (trailing slash)")
	})
	t.Run("src/** rejects same-prefix siblings", func(t *testing.T) {
		r := writeSet(t, "src/**")
		assertDenied(t, r.AllowsWrite("srcx/a"), "src/** write srcx/a")
	})
	t.Run("src/** allows real descendants", func(t *testing.T) {
		r := writeSet(t, "src/**")
		assertAllowed(t, r.AllowsWrite("src/a/b.txt"), "src/** write src/a/b.txt")
		assertAllowed(t, r.AllowsWrite("src/a"), "src/** write src/a")
	})
	t.Run("*.txt allows the root directory only", func(t *testing.T) {
		r := writeSet(t, "*.txt")
		assertAllowed(t, r.AllowsWrite("a.txt"), "*.txt write a.txt")
		assertAllowed(t, r.AllowsWrite("notes.txt"), "*.txt write notes.txt")
		assertDenied(t, r.AllowsWrite("dir/a.txt"), "*.txt write dir/a.txt")
		assertDenied(t, r.AllowsWrite("a.txtx"), "*.txt write a.txtx")
		assertDenied(t, r.AllowsWrite("a"), "*.txt write a")
	})
	t.Run("read patterns are equally conservative", func(t *testing.T) {
		r := readSet(t, "src/**")
		assertAllowed(t, r.AllowsRead("src/main.go"), "src/** read src/main.go")
		assertDenied(t, r.AllowsRead("src"), "src/** read src")
		assertDenied(t, r.AllowsRead("srcx/main.go"), "src/** read srcx/main.go")
		assertDenied(t, r.AllowsRead("src/../secret"), "src/** read src/../secret")
	})
	t.Run("double star only matches a whole segment", func(t *testing.T) {
		r := readSet(t, "a/**/x")
		assertAllowed(t, r.AllowsRead("a/b/x"), "a/**/x read a/b/x")
		assertAllowed(t, r.AllowsRead("a/b/c/x"), "a/**/x read a/b/c/x")
		assertDenied(t, r.AllowsRead("a/x"), "a/**/x reads a/x (** requires at least one segment)")
		assertAllowed(t, readSet(t, "a/*b*/x").AllowsRead("a/xb/x"), "an in-segment ** is equivalent to *")
	})
}

func TestUnlimitedBudgetWithinFiniteParent(t *testing.T) {
	parent := mustGrant(t, Options{Read: []string{"**"}, MaxBytes: 100, MaxAtoms: 10})

	cases := []struct {
		name  string
		child Options
	}{
		{"write budget unlimited", Options{Read: []string{"**"}, MaxBytes: -1, MaxAtoms: 10}},
		{"atom budget unlimited", Options{Read: []string{"**"}, MaxBytes: 100, MaxAtoms: -1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			child := mustGrant(t, tc.child)
			err := child.Within(parent)
			if err == nil {
				t.Fatal("a finite parent must not contain unlimited child rights")
			}
			if !strings.Contains(err.Error(), "unlimited") {
				t.Fatalf("error should mention the unlimited difference, got: %v", err)
			}
			if _, err := Attenuate(parent, child); err == nil {
				t.Fatal("Attenuate must reject as well")
			}
		})
	}
}

func TestFiniteBudgetWithinUnlimitedParent(t *testing.T) {
	parent := mustGrant(t, Options{Read: []string{"**"}, MaxBytes: -1, MaxAtoms: -1})
	for _, opts := range []Options{
		{Read: []string{"**"}, MaxBytes: 100, MaxAtoms: 10},
		{Read: []string{"**"}},
		{Read: []string{"**"}, MaxBytes: -1, MaxAtoms: -1},
	} {
		child := mustGrant(t, opts)
		if err := child.Within(parent); err != nil {
			t.Fatalf("an unlimited parent should contain %+v, got: %v", opts, err)
		}
		narrowed := mustAttenuate(t, parent, child)
		if narrowed.MaxBytes() != opts.MaxBytes || narrowed.MaxAtoms() != opts.MaxAtoms {
			t.Fatalf("budget was not preserved as-is: got %d/%d", narrowed.MaxBytes(), narrowed.MaxAtoms())
		}
	}
}

func TestNegativeBudgetRejected(t *testing.T) {
	cases := []Options{
		{MaxBytes: -2},
		{MaxAtoms: -2},
		{MaxBytes: -100, MaxAtoms: -1},
		{MaxBytes: -1, MaxAtoms: -100},
	}
	for _, opts := range cases {
		if _, err := Grant(opts); err == nil {
			t.Fatalf("Grant(%+v) should reject negatives other than -1", opts)
		}
	}
	if _, err := Grant(Options{MaxBytes: -1, MaxAtoms: -1}); err != nil {
		t.Fatalf("Grant should accept -1 (no limit): %v", err)
	}
}

func TestUnlimitedBudgetGrantsWriteAndExec(t *testing.T) {
	r := mustGrant(t, Options{
		Read:     []string{"**"},
		Write:    []string{"**"},
		Exec:     []string{"git"},
		MaxBytes: -1,
		MaxAtoms: -1,
	})
	assertAllowed(t, r.AllowsWrite("a/b.txt"), "unlimited write budget writes a/b.txt")
	assertAllowed(t, r.AllowsExec("git"), "unlimited atom budget executes git")
	if r.MaxBytes() != -1 || r.MaxAtoms() != -1 {
		t.Fatalf("getter should return -1, got %d/%d", r.MaxBytes(), r.MaxAtoms())
	}
}

func TestAttenuateNarrows(t *testing.T) {
	user := mustGrant(t, Options{
		Read:     []string{"src/**", "spec/*.md"},
		Write:    []string{"out/**"},
		Exec:     []string{"go", "git"},
		Net:      true,
		MaxBytes: 1024,
		MaxAtoms: 20,
	})
	cases := []struct {
		name  string
		child Options
	}{
		{"literal path narrows", Options{Read: []string{"src/main.go"}}},
		{"segment pattern narrows", Options{Read: []string{"src/*.go"}}},
		{"wildcard narrows", Options{Read: []string{"src/*/x"}}},
		{"read only", Options{Read: []string{"src/a/**"}, MaxBytes: 0}},
		{"budget narrows", Options{Write: []string{"out/a.txt"}, MaxBytes: 10, MaxAtoms: 1}},
		{"network off", Options{Net: false, MaxBytes: 1}},
		{"budget reduced to zero", Options{MaxBytes: 0, MaxAtoms: 0}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := mustAttenuate(t, user, mustGrant(t, tc.child))
			if !reflect.DeepEqual(got.read, tc.child.Read) {
				t.Errorf("derived rights should keep the child's read patterns, got %v", got.read)
			}
			if got.MaxBytes() != tc.child.MaxBytes || got.MaxAtoms() != tc.child.MaxAtoms {
				t.Errorf("derived rights should keep the child's budget, got %d/%d", got.MaxBytes(), got.MaxAtoms())
			}
		})
	}

	parent := Rights{read: []string{"src/*"}}
	assertAllowed(t, func() error { return mustAttenuate(t, parent, Rights{read: []string{"src/a*"}}).Within(parent) }(), "src/a* ⊆ src/*")
	parent2 := Rights{read: []string{"src/*.go"}}
	assertAllowed(t, func() error { return mustAttenuate(t, parent2, Rights{read: []string{"src/a*.go"}}).Within(parent2) }(), "src/a*.go ⊆ src/*.go")
	parent3 := Rights{read: []string{"a/**"}}
	assertAllowed(t, func() error { return mustAttenuate(t, parent3, Rights{read: []string{"a/b/**"}}).Within(parent3) }(), "a/b/** ⊆ a/**")
}

func TestExecExactNameAndBudget(t *testing.T) {
	r := mustGrant(t, Options{Exec: []string{"git", "go"}, MaxAtoms: 5})
	assertAllowed(t, r.AllowsExec("git"), "exec git")
	assertDenied(t, r.AllowsExec("rm"), "exec rm")
	assertDenied(t, r.AllowsExec("Git"), "exec Git (different case)")
	assertDenied(t, r.AllowsExec("git.exe"), "exec git.exe")
	assertDenied(t, r.AllowsExec("/usr/bin/git"), "exec absolute path")
	assertDenied(t, r.AllowsExec(`C:\bin\git`), "exec Windows path")

	noAtoms := mustAttenuate(t, r, mustGrant(t, Options{Exec: []string{"git"}, MaxAtoms: 0}))
	assertDenied(t, noAtoms.AllowsExec("git"), "exec git with MaxAtoms=0")
}

func TestWriteBudgetZeroDenies(t *testing.T) {
	r := mustAttenuate(t,
		mustGrant(t, Options{Write: []string{"**"}, MaxBytes: 10}),
		mustGrant(t, Options{Write: []string{"**"}, MaxBytes: 0}),
	)
	assertDenied(t, r.AllowsWrite("a.txt"), "write a.txt with MaxBytes=0 (0 means no write)")

	positive := mustAttenuate(t,
		mustGrant(t, Options{Write: []string{"**"}, MaxBytes: 10}),
		mustGrant(t, Options{Write: []string{"**"}, MaxBytes: 1}),
	)
	assertAllowed(t, positive.AllowsWrite("a.txt"), "write a.txt with MaxBytes=1")
}

func TestInvalidPatternRejected(t *testing.T) {
	for _, pattern := range []string{"", "/a", "a/", "a//b", "a/../b", `a\b`, "a:b"} {
		t.Run(pattern, func(t *testing.T) {
			if _, err := Grant(Options{Read: []string{pattern}}); err == nil {
				t.Fatalf("invalid read pattern %q should be rejected", pattern)
			}
			if _, err := Grant(Options{Write: []string{pattern}}); err == nil {
				t.Fatalf("invalid write pattern %q should be rejected", pattern)
			}
		})
	}
}

func TestInvalidExecNameRejected(t *testing.T) {
	for _, program := range []string{"", ".", "..", "a/b", `a\b`, "C:/git", "git\x00"} {
		t.Run(program, func(t *testing.T) {
			if _, err := Grant(Options{Exec: []string{program}}); err == nil {
				t.Fatalf("invalid program name %q should be rejected", program)
			}
		})
	}
}

func TestInvalidPathsAlwaysDenied(t *testing.T) {
	write := writeSet(t, "**")
	read := readSet(t, "**")
	bad := []string{
		"",
		"/etc/passwd",
		`C:\Windows\system32`,
		"C:/Windows/system32",
		`a\b`,
		"a//b",
		"a/",
		"a/./b",
		"a/../b",
		"../a",
		"a:b",
		"a\x00b",
		"a\nb",
	}
	for _, path := range bad {
		assertDenied(t, write.AllowsWrite(path), "write invalid path %q", path)
		assertDenied(t, read.AllowsRead(path), "read invalid path %q", path)
	}
}

func TestAttenuateCopiesSlices(t *testing.T) {
	child := Rights{read: []string{"src/**"}, maxBytes: 1}
	got := mustAttenuate(t, Rights{read: []string{"**"}, maxBytes: 10}, child)
	child.read[0] = "**"
	if got.read[0] != "src/**" {
		t.Fatalf("derived rights must not share the child's backing array, got %q", got.read[0])
	}
	if err := got.AllowsRead("etc/passwd"); err == nil {
		t.Fatal("derived rights were widened by a later change to the child")
	}
}
