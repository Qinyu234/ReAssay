package auth_test

// 这个文件故意用外层包视角（package auth_test）写：它只能看到 auth 包导出的
// 东西。Rights 的字段不导出，所以这里既不能字面量拼权限，也不能事后改字段；
// 想拿到权限只有 Grant，想收窄只有 Attenuate。下面这些测试就是“包外到底能
// 干什么、不能干什么”的可执行说明。

import (
	"reflect"
	"strings"
	"testing"

	"reassay/auth"
)

func grant(t *testing.T, opts auth.Options) auth.Rights {
	t.Helper()
	rights, err := auth.Grant(opts)
	if err != nil {
		t.Fatalf("Grant(%+v) 意外失败：%v", opts, err)
	}
	return rights
}

func TestExternalOnlyGrantAndAttenuate(t *testing.T) {
	user := grant(t, auth.Options{
		Read:     []string{"src/**"},
		Write:    []string{"out/**"},
		Exec:     []string{"git"},
		Net:      true,
		MaxBytes: -1,
		MaxAtoms: -1,
	})
	if user.MaxBytes() != -1 || user.MaxAtoms() != -1 {
		t.Fatalf("无上限应通过 getter 读回 -1，得到 %d/%d", user.MaxBytes(), user.MaxAtoms())
	}

	session := grant(t, auth.Options{
		Read:     []string{"src/a/**"},
		MaxBytes: 100,
		MaxAtoms: 5,
	})
	narrowed, err := auth.Attenuate(user, session)
	if err != nil {
		t.Fatalf("session 应在 user 之内：%v", err)
	}
	if narrowed.MaxBytes() != 100 || narrowed.MaxAtoms() != 5 {
		t.Fatalf("派生后预算应保留，得到 %d/%d", narrowed.MaxBytes(), narrowed.MaxAtoms())
	}
	if err := narrowed.AllowsRead("src/a/b.go"); err != nil {
		t.Fatalf("应允许读取 src/a/b.go：%v", err)
	}
	if err := narrowed.AllowsRead("src/b.go"); err == nil {
		t.Fatal("session 之外的路径不应被允许")
	}
	// 收窄时没带写模式和预算，写权限必须消失，而不是从 user 继承。
	if err := narrowed.AllowsWrite("out/a.txt"); err == nil {
		t.Fatal("narrowed 没有写权限，不应允许写")
	}

	// 反向派生：从窄权限里再拿到宽权限，必须失败。
	if _, err := auth.Attenuate(narrowed, user); err == nil {
		t.Fatal("Attenuate 不应允许把权限变宽")
	}
	if err := user.Within(narrowed); err == nil {
		t.Fatal("user 不应被 narrowed 包含")
	}
}

func TestExternalZeroValueAndBudgetSemantics(t *testing.T) {
	var zero auth.Rights
	if err := zero.AllowsRead("a.txt"); err == nil {
		t.Fatal("零值不应允许读")
	}
	if err := zero.AllowsWrite("a.txt"); err == nil {
		t.Fatal("零值不应允许写")
	}
	if err := zero.AllowsExec("git"); err == nil {
		t.Fatal("零值不应允许执行")
	}
	if zero.MaxBytes() != 0 || zero.MaxAtoms() != 0 {
		t.Fatalf("零值预算应为 0，得到 %d/%d", zero.MaxBytes(), zero.MaxAtoms())
	}

	// 0 = 不许，-1 = 不设上限。忘了设预算时拿到的是拒绝，而不是无限。
	noWrite := grant(t, auth.Options{Write: []string{"**"}, MaxBytes: 0})
	if err := noWrite.AllowsWrite("a.txt"); err == nil {
		t.Fatal("MaxBytes=0 时不应允许写")
	}
	unlimited := grant(t, auth.Options{Write: []string{"**"}, Exec: []string{"git"}, MaxBytes: -1, MaxAtoms: -1})
	if err := unlimited.AllowsWrite("a.txt"); err != nil {
		t.Fatalf("MaxBytes=-1 应允许写：%v", err)
	}
	if err := unlimited.AllowsExec("git"); err != nil {
		t.Fatalf("MaxAtoms=-1 应允许执行：%v", err)
	}
}

func TestExternalGrantValidation(t *testing.T) {
	invalid := []auth.Options{
		{MaxBytes: -2},
		{MaxAtoms: -2},
		{Read: []string{"../etc"}},
		{Write: []string{"a/../../b"}},
		{Exec: []string{"/usr/bin/git"}},
	}
	for _, opts := range invalid {
		if _, err := auth.Grant(opts); err == nil {
			t.Fatalf("Grant(%+v) 应失败", opts)
		}
	}
}

func TestExternalRightsHasNoExportedFields(t *testing.T) {
	typ := reflect.TypeOf(auth.Rights{})
	if typ.NumField() == 0 {
		t.Fatal("Rights 不应变成空结构体")
	}
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.PkgPath == "" {
			t.Errorf("包外能看到 Rights.%s 字段；它必须不导出", field.Name)
		}
	}

	// Options 是用户层输入，字段反而是导出的；两者不能混为一谈。
	options := reflect.TypeOf(auth.Options{})
	if options.NumField() == 0 {
		t.Fatal("Options 不应为空")
	}
	for i := 0; i < options.NumField(); i++ {
		if options.Field(i).PkgPath != "" {
			t.Errorf("Options.%s 应导出，方便用户层构造授权", options.Field(i).Name)
		}
	}
}

func TestExternalUnlimitedWithinFinite(t *testing.T) {
	finite := grant(t, auth.Options{Read: []string{"**"}, MaxBytes: 100})
	unlimited := grant(t, auth.Options{Read: []string{"**"}, MaxBytes: -1})
	err := unlimited.Within(finite)
	if err == nil {
		t.Fatal("有限父权限不应包含无上限子权限")
	}
	if !strings.Contains(err.Error(), "不设上限") {
		t.Fatalf("错误应说明差在无上限，得到：%v", err)
	}
}
