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

// ---------------------------------------------------------------------------
// 测试用的小工具：所有“合法”权限都从 Attenuate 派生，顺便让测试本身示范
// 「只能衰减」该怎么用。
// ---------------------------------------------------------------------------

func mustAttenuate(t *testing.T, parent, child Rights) Rights {
	t.Helper()
	got, err := Attenuate(parent, child)
	if err != nil {
		t.Fatalf("Attenuate(%+v, %+v) 意外失败：%v", parent, child, err)
	}
	return got
}

// writeSet 构造一组只带写模式的权限。MaxBytes 必须显式给出：0 表示不许写，
// 所以路径匹配测试必须真的授予一个预算，否则测到的是预算闸门而不是匹配。
func writeSet(t *testing.T, patterns ...string) Rights {
	t.Helper()
	return mustAttenuate(t,
		Rights{Write: []string{"**"}, MaxBytes: 1 << 20},
		Rights{Write: patterns, MaxBytes: 1 << 20},
	)
}

func readSet(t *testing.T, patterns ...string) Rights {
	t.Helper()
	return mustAttenuate(t,
		Rights{Read: []string{"**"}},
		Rights{Read: patterns},
	)
}

func assertDenied(t *testing.T, err error, what string, args ...any) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s：本应拒绝，却放行了", fmt.Sprintf(what, args...))
	}
}

func assertAllowed(t *testing.T, err error, what string, args ...any) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s：本应放行，却被拒绝：%v", fmt.Sprintf(what, args...), err)
	}
}

// ---------------------------------------------------------------------------
// A1 自反
// ---------------------------------------------------------------------------

func TestA1SelfWithin(t *testing.T) {
	cases := []struct {
		name  string
		right Rights
	}{
		{"零值", Rights{}},
		{"只有读", Rights{Read: []string{"src/**"}}},
		{"只有写和预算", Rights{Write: []string{"*.txt"}, MaxBytes: 10}},
		{"只有执行和预算", Rights{Exec: []string{"git"}, MaxAtoms: 1}},
		{"只有网络", Rights{Net: true}},
		{"全字段", Rights{
			Read:     []string{"src/*.go", "spec/**"},
			Write:    []string{"out/**"},
			Exec:     []string{"go", "git"},
			Net:      true,
			MaxBytes: 100,
			MaxAtoms: 5,
		}},
		// 畸形字面量也应该满足自反：相等的两份权限当然互相包含。这是 A1
		// 对“任意 Rights”成立的必要条件，也说明合不合法由 Within 的其它
		// 分支负责，不该靠自反来兜底。
		{"畸形模式字面量", Rights{Read: []string{"../etc"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.right.Within(tc.right); err != nil {
				t.Fatalf("r.Within(r) 必须为 nil，得到：%v", err)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// A2 传递
// ---------------------------------------------------------------------------

func TestA2Transitive(t *testing.T) {
	user := Rights{
		Read:     []string{"**"},
		Write:    []string{"**"},
		Exec:     []string{"go", "git", "rm"},
		Net:      true,
		MaxBytes: 1 << 20,
		MaxAtoms: 1000,
	}
	session := mustAttenuate(t, user, Rights{
		Read:     []string{"src/**"},
		Write:    []string{"src/**"},
		Exec:     []string{"go"},
		Net:      true,
		MaxBytes: 4096,
		MaxAtoms: 100,
	})
	atom := mustAttenuate(t, session, Rights{
		Read:     []string{"src/a/*.go"},
		Write:    []string{"src/a/**"},
		Exec:     []string{"go"},
		Net:      false,
		MaxBytes: 64,
		MaxAtoms: 1,
	})

	if err := session.Within(user); err != nil {
		t.Fatalf("session ⊆ user：%v", err)
	}
	if err := atom.Within(session); err != nil {
		t.Fatalf("atom ⊆ session：%v", err)
	}
	// 传递：atom ⊆ user 必须直接成立，而不是靠两次判定“碰巧”。
	if err := atom.Within(user); err != nil {
		t.Fatalf("传递性失败：atom ⊆ user 应成立，得到：%v", err)
	}

	// 纯模式链，覆盖 ** 至少吃一段的边界。
	a := Rights{Read: []string{"a/b/c"}}
	b := Rights{Read: []string{"a/**"}}
	c := Rights{Read: []string{"**"}}
	if err := a.Within(b); err != nil {
		t.Fatalf("a ⊆ b：%v", err)
	}
	if err := b.Within(c); err != nil {
		t.Fatalf("b ⊆ c：%v", err)
	}
	if err := a.Within(c); err != nil {
		t.Fatalf("传递性失败：a ⊆ c，得到：%v", err)
	}

	// 反向不成立，避免把“链”测成永远真。
	wide := Rights{Read: []string{"**"}, MaxBytes: 1}
	narrow := Rights{Read: []string{"src/**"}}
	if err := narrow.Within(wide); err != nil {
		t.Fatalf("narrow ⊆ wide：%v", err)
	}
	if err := wide.Within(narrow); err == nil {
		t.Fatal("wide ⊆ narrow 不应成立")
	}
}

// ---------------------------------------------------------------------------
// A3 空集
// ---------------------------------------------------------------------------

func TestA3EmptySet(t *testing.T) {
	empty := Rights{}

	parents := []Rights{
		{},
		{Read: []string{"**"}},
		{Write: []string{"**"}, MaxBytes: 1},
		{Exec: []string{"git"}, MaxAtoms: 1},
		{Net: true},
		{Read: []string{"a/**"}, Write: []string{"b/**"}, Exec: []string{"go"}, Net: true, MaxBytes: 9, MaxAtoms: 2},
	}
	for i, parent := range parents {
		if err := empty.Within(parent); err != nil {
			t.Fatalf("parent[%d]：空 Rights 必须 ⊆ 任何 Rights，得到：%v", i, err)
		}
	}

	nonEmpty := []struct {
		name  string
		right Rights
	}{
		{"多一条读", Rights{Read: []string{"a"}}},
		{"多一条写", Rights{Write: []string{"a"}}},
		{"多一个执行", Rights{Exec: []string{"git"}}},
		{"网络为真", Rights{Net: true}},
		{"有写预算", Rights{MaxBytes: 1}},
		{"有原子预算", Rights{MaxAtoms: 1}},
		{"负预算也是非空", Rights{MaxBytes: -1}},
		{"负原子也是非空", Rights{MaxAtoms: -1}},
	}
	for _, tc := range nonEmpty {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.right.Within(empty); err == nil {
				t.Fatalf("%+v 不应 ⊆ 空 Rights", tc.right)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// A4 不能变宽：逐项各一条
// ---------------------------------------------------------------------------

func TestA4CannotWiden(t *testing.T) {
	parent := Rights{
		Read:     []string{"src/**"},
		Write:    []string{"out/**"},
		Exec:     []string{"git"},
		Net:      false,
		MaxBytes: 100,
		MaxAtoms: 10,
	}

	assertWidening := func(t *testing.T, child Rights, wantInError string) {
		t.Helper()
		got, err := Attenuate(parent, child)
		if err == nil {
			t.Fatalf("Attenuate 本应拒绝变宽，却返回了 %+v", got)
		}
		if !reflect.DeepEqual(got, Rights{}) {
			t.Fatalf("失败时必须返回零值权限，得到 %+v", got)
		}
		if !strings.Contains(err.Error(), wantInError) {
			t.Fatalf("错误应说明差在 %q，得到：%v", wantInError, err)
		}
		if err := child.Within(parent); err == nil {
			t.Fatal("Within 与 Attenuate 必须给出一致结论")
		}
	}

	t.Run("多一条Read", func(t *testing.T) {
		child := parent
		child.Read = append(append([]string{}, parent.Read...), "etc/**")
		assertWidening(t, child, "读")
	})
	t.Run("多一条Write", func(t *testing.T) {
		child := parent
		child.Write = append(append([]string{}, parent.Write...), "etc/**")
		assertWidening(t, child, "写")
	})
	t.Run("多一个Exec", func(t *testing.T) {
		child := parent
		child.Exec = append(append([]string{}, parent.Exec...), "rm")
		assertWidening(t, child, "执行")
	})
	t.Run("Net从false到true", func(t *testing.T) {
		child := parent
		child.Net = true
		assertWidening(t, child, "网络")
	})
	t.Run("MaxBytes变大", func(t *testing.T) {
		child := parent
		child.MaxBytes = parent.MaxBytes + 1
		assertWidening(t, child, "写预算")
	})
	t.Run("MaxAtoms变大", func(t *testing.T) {
		child := parent
		child.MaxAtoms = parent.MaxAtoms + 1
		assertWidening(t, child, "原子数")
	})
}

// ---------------------------------------------------------------------------
// A5 没有其他构造器；零值拒绝一切
// ---------------------------------------------------------------------------

func TestA5ZeroValueDeniesEverything(t *testing.T) {
	var zero Rights
	assertDenied(t, zero.AllowsRead("a.txt"), "零值读 a.txt")
	assertDenied(t, zero.AllowsWrite("a.txt"), "零值写 a.txt")
	assertDenied(t, zero.AllowsExec("git"), "零值执行 git")

	// 只配置预算或只打开 Net，都不能凭空产生读/写/执行权限。
	partial := []Rights{
		{Net: true},
		{MaxBytes: 100, MaxAtoms: 100},
		{Net: true, MaxBytes: 100, MaxAtoms: 100},
	}
	for i, r := range partial {
		assertDenied(t, r.AllowsRead("a"), "partial[%d] 读", i)
		assertDenied(t, r.AllowsWrite("a"), "partial[%d] 写", i)
		assertDenied(t, r.AllowsExec("git"), "partial[%d] 执行", i)
	}
}

// TestA5ExportedSurfaceMinimal 直接读本包的源码，确保没有多出来的导出入口。
// 运行时反射拿不到包级函数，但 AST 可以：只要有人新增一个返回 Rights 的
// 导出函数，这个测试就会失败。
func TestA5ExportedSurfaceMinimal(t *testing.T) {
	found := map[string]bool{}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("读包目录：%v", err)
	}
	fset := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatalf("解析 %s：%v", name, err)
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
						if ast.IsExported(s.Name.Name) {
							found["type "+s.Name.Name] = true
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
		"func Attenuate":            true,
		"method Rights.Within":      true,
		"method Rights.AllowsRead":  true,
		"method Rights.AllowsWrite": true,
		"method Rights.AllowsExec":  true,
	}
	for name := range found {
		if !want[name] {
			t.Errorf("出现了规格之外的导出 API：%s", name)
		}
	}
	for name := range want {
		if !found[name] {
			t.Errorf("缺少导出 API：%s", name)
		}
	}

	// 方法集合也钉一下：多一个导出方法就是多一个构造/放宽入口。
	if got := reflect.TypeOf(Rights{}).NumMethod(); got != 4 {
		t.Errorf("Rights 的导出方法数应为 4，得到 %d", got)
	}
	fields := map[string]bool{
		"Read": true, "Write": true, "Exec": true,
		"Net": true, "MaxBytes": true, "MaxAtoms": true,
	}
	typ := reflect.TypeOf(Rights{})
	if typ.NumField() != len(fields) {
		t.Errorf("Rights 字段数应为 %d，得到 %d", len(fields), typ.NumField())
	}
	for i := 0; i < typ.NumField(); i++ {
		if !fields[typ.Field(i).Name] {
			t.Errorf("出现了规格之外的字段：%s", typ.Field(i).Name)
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

// ---------------------------------------------------------------------------
// A6 保守匹配
// ---------------------------------------------------------------------------

func TestA6ConservativeMatching(t *testing.T) {
	t.Run("src星号星号不允许父目录穿越", func(t *testing.T) {
		r := writeSet(t, "src/**")
		assertDenied(t, r.AllowsWrite("src/../../etc/passwd"), "src/** 写 src/../../etc/passwd")
		assertDenied(t, r.AllowsWrite("src/../etc/passwd"), "src/** 写 src/../etc/passwd")
	})
	t.Run("src星号星号不允许目录本身", func(t *testing.T) {
		r := writeSet(t, "src/**")
		assertDenied(t, r.AllowsWrite("src"), "src/** 写 src")
		assertDenied(t, r.AllowsWrite("src/"), "src/** 写 src/（尾随斜杠）")
	})
	t.Run("src星号星号不允许同前缀兄弟", func(t *testing.T) {
		r := writeSet(t, "src/**")
		assertDenied(t, r.AllowsWrite("srcx/a"), "src/** 写 srcx/a")
	})
	t.Run("src星号星号允许真实后代", func(t *testing.T) {
		r := writeSet(t, "src/**")
		assertAllowed(t, r.AllowsWrite("src/a/b.txt"), "src/** 写 src/a/b.txt")
		assertAllowed(t, r.AllowsWrite("src/a"), "src/** 写 src/a")
	})
	t.Run("星号点txt只允许根目录", func(t *testing.T) {
		r := writeSet(t, "*.txt")
		assertAllowed(t, r.AllowsWrite("a.txt"), "*.txt 写 a.txt")
		assertAllowed(t, r.AllowsWrite("notes.txt"), "*.txt 写 notes.txt")
		assertDenied(t, r.AllowsWrite("dir/a.txt"), "*.txt 写 dir/a.txt")
		assertDenied(t, r.AllowsWrite("a.txtx"), "*.txt 写 a.txtx")
		assertDenied(t, r.AllowsWrite("a"), "*.txt 写 a")
	})
	t.Run("读模式同样保守", func(t *testing.T) {
		r := readSet(t, "src/**")
		assertAllowed(t, r.AllowsRead("src/main.go"), "src/** 读 src/main.go")
		assertDenied(t, r.AllowsRead("src"), "src/** 读 src")
		assertDenied(t, r.AllowsRead("srcx/main.go"), "src/** 读 srcx/main.go")
		assertDenied(t, r.AllowsRead("src/../secret"), "src/** 读 src/../secret")
	})
	t.Run("双星只作为整段生效", func(t *testing.T) {
		r := readSet(t, "a/**/x")
		assertAllowed(t, r.AllowsRead("a/b/x"), "a/**/x 读 a/b/x")
		assertAllowed(t, r.AllowsRead("a/b/c/x"), "a/**/x 读 a/b/c/x")
		assertDenied(t, r.AllowsRead("a/x"), "a/**/x 读 a/x（** 至少一段）")
		assertAllowed(t, readSet(t, "a/*b*/x").AllowsRead("a/xb/x"), "段内 ** 等价于 *")
	})
}

// ---------------------------------------------------------------------------
// 正向衰减：粒度更细的权限必须能派生出来
// ---------------------------------------------------------------------------

func TestAttenuateNarrows(t *testing.T) {
	user := Rights{
		Read:     []string{"src/**", "spec/*.md"},
		Write:    []string{"out/**"},
		Exec:     []string{"go", "git"},
		Net:      true,
		MaxBytes: 1024,
		MaxAtoms: 20,
	}
	cases := []struct {
		name  string
		child Rights
	}{
		{"字面路径收窄", Rights{Read: []string{"src/main.go"}}},
		{"段模式收窄", Rights{Read: []string{"src/*.go"}}},
		{"通配收窄", Rights{Read: []string{"src/*/x"}}},
		{"只读", Rights{Read: []string{"src/a/**"}, MaxBytes: 0}},
		{"预算收窄", Rights{Write: []string{"out/a.txt"}, MaxBytes: 10, MaxAtoms: 1}},
		{"关闭网络", Rights{Net: false, MaxBytes: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := mustAttenuate(t, user, tc.child)
			if !reflect.DeepEqual(got.Read, tc.child.Read) {
				t.Errorf("派生结果应保留 child 的读模式，得到 %v", got.Read)
			}
		})
	}

	parent := Rights{Read: []string{"src/*"}}
	assertAllowed(t, func() error { return mustAttenuate(t, parent, Rights{Read: []string{"src/a*"}}).Within(parent) }(), "src/a* ⊆ src/*")
	parent2 := Rights{Read: []string{"src/*.go"}}
	assertAllowed(t, func() error { return mustAttenuate(t, parent2, Rights{Read: []string{"src/a*.go"}}).Within(parent2) }(), "src/a*.go ⊆ src/*.go")
	parent3 := Rights{Read: []string{"a/**"}}
	assertAllowed(t, func() error { return mustAttenuate(t, parent3, Rights{Read: []string{"a/b/**"}}).Within(parent3) }(), "a/b/** ⊆ a/**")
}

// ---------------------------------------------------------------------------
// 执行与预算：零预算就是没有权限，程序名必须精确
// ---------------------------------------------------------------------------

func TestExecExactNameAndBudget(t *testing.T) {
	r := mustAttenuate(t,
		Rights{Exec: []string{"git", "go"}, MaxAtoms: 5},
		Rights{Exec: []string{"git", "go"}, MaxAtoms: 5},
	)
	assertAllowed(t, r.AllowsExec("git"), "执行 git")
	assertDenied(t, r.AllowsExec("rm"), "执行 rm")
	assertDenied(t, r.AllowsExec("Git"), "执行 Git（大小写不同）")
	assertDenied(t, r.AllowsExec("git.exe"), "执行 git.exe")
	assertDenied(t, r.AllowsExec("/usr/bin/git"), "执行绝对路径")
	assertDenied(t, r.AllowsExec(`C:\bin\git`), "执行 Windows 路径")

	noAtoms := mustAttenuate(t, r, Rights{Exec: []string{"git"}, MaxAtoms: 0})
	assertDenied(t, noAtoms.AllowsExec("git"), "MaxAtoms=0 时执行 git")
}

func TestWriteBudgetZeroDenies(t *testing.T) {
	r := mustAttenuate(t,
		Rights{Write: []string{"**"}, MaxBytes: 10},
		Rights{Write: []string{"**"}, MaxBytes: 0},
	)
	assertDenied(t, r.AllowsWrite("a.txt"), "MaxBytes=0 时写 a.txt（0 表示不许写）")

	positive := mustAttenuate(t,
		Rights{Write: []string{"**"}, MaxBytes: 10},
		Rights{Write: []string{"**"}, MaxBytes: 1},
	)
	assertAllowed(t, positive.AllowsWrite("a.txt"), "MaxBytes=1 时写 a.txt")
}

// ---------------------------------------------------------------------------
// 非法路径一律拒绝，即使模式本身是 **
// ---------------------------------------------------------------------------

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
		assertDenied(t, write.AllowsWrite(path), "写非法路径 %q", path)
		assertDenied(t, read.AllowsRead(path), "读非法路径 %q", path)
	}
}

// ---------------------------------------------------------------------------
// 非法模式不会被当成“空集”静默接受
// ---------------------------------------------------------------------------

func TestInvalidPatternRejected(t *testing.T) {
	for _, pattern := range []string{"", "/a", "a/", "a//b", "a/../b", `a\b`, "a:b"} {
		t.Run(pattern, func(t *testing.T) {
			_, err := Attenuate(Rights{Read: []string{"**"}}, Rights{Read: []string{pattern}})
			if err == nil {
				t.Fatalf("非法模式 %q 应被拒绝", pattern)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// 派生结果与参数不共享切片
// ---------------------------------------------------------------------------

func TestAttenuateCopiesSlices(t *testing.T) {
	child := Rights{Read: []string{"src/**"}, MaxBytes: 1}
	got := mustAttenuate(t, Rights{Read: []string{"**"}, MaxBytes: 10}, child)
	child.Read[0] = "**"
	if got.Read[0] != "src/**" {
		t.Fatalf("派生结果不应与 child 共享底层数组，得到 %q", got.Read[0])
	}
	if err := got.AllowsRead("etc/passwd"); err == nil {
		t.Fatal("派生结果被 child 的后续修改带宽了")
	}
}
