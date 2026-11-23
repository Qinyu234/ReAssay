package perm

import (
	"encoding/hex"
	"reflect"
	"strings"
	"testing"

	"reassay/auth"
)

func testScope() Scope {
	return Scope{
		WorkspaceID:     "ws-1",
		PathPrefix:      "src",
		SessionID:       "sess-1",
		ConfigurationID: "cfg-1",
	}
}

func testOptions() Options {
	return Options{
		Options: auth.Options{
			Read:     []string{"src/**"},
			Write:    []string{"src/**"},
			Exec:     []string{"go", "git"},
			MaxBytes: 1024,
			MaxAtoms: 16,
		},
		Scope: testScope(),
		Kinds: []Kind{KindRead, KindWrite, KindExecute},
	}
}

func mustGrant(t *testing.T, opts Options) Capability {
	t.Helper()
	capability, err := Grant(opts)
	if err != nil {
		t.Fatalf("Grant: %v", err)
	}
	return capability
}

func TestAttenuateNarrows(t *testing.T) {
	parent := mustGrant(t, testOptions())
	opts := testOptions()
	opts.Scope.PathPrefix = "src/pkg"
	opts.Kinds = []Kind{KindRead, KindWrite}
	opts.MaxBytes = 512
	opts.MaxAtoms = 8
	child := mustGrant(t, opts)

	narrowed, err := Attenuate(parent, child)
	if err != nil {
		t.Fatalf("Attenuate: %v", err)
	}
	if narrowed.Scope().PathPrefix != "src/pkg" {
		t.Fatalf("路径范围 = %q，想要 src/pkg", narrowed.Scope().PathPrefix)
	}
	if err := narrowed.AllowsRead("src/pkg/main.go"); err != nil {
		t.Fatalf("窄化后应可读: %v", err)
	}
	if err := narrowed.AllowsRead("src/other/main.go"); err == nil {
		t.Fatal("窄化后不该读到路径范围外的文件")
	}
	if narrowed.Digest() == parent.Digest() {
		t.Fatal("窄化后的摘要应与父能力不同")
	}
}

func TestAttenuateRejectsScopeWidening(t *testing.T) {
	parent := mustGrant(t, testOptions())
	cases := []struct {
		name   string
		mutate func(*Scope)
	}{
		{"path to root", func(s *Scope) { s.PathPrefix = "" }},
		{"path sibling", func(s *Scope) { s.PathPrefix = "lib" }},
		{"path shared prefix", func(s *Scope) { s.PathPrefix = "srcx" }},
		{"workspace other", func(s *Scope) { s.WorkspaceID = "ws-2" }},
		{"workspace wildcard", func(s *Scope) { s.WorkspaceID = "" }},
		{"session other", func(s *Scope) { s.SessionID = "sess-2" }},
		{"session wildcard", func(s *Scope) { s.SessionID = "" }},
		{"configuration other", func(s *Scope) { s.ConfigurationID = "cfg-2" }},
		{"configuration wildcard", func(s *Scope) { s.ConfigurationID = "" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := testOptions()
			tc.mutate(&opts.Scope)
			child := mustGrant(t, opts)
			if _, err := Attenuate(parent, child); err == nil {
				t.Fatalf("范围变宽 %s 应被拒绝", tc.name)
			}
		})
	}
}

func TestAttenuateRejectsDelegateAddition(t *testing.T) {
	parent := mustGrant(t, testOptions())
	opts := testOptions()
	opts.Delegate = true
	child := mustGrant(t, opts)
	if _, err := Attenuate(parent, child); err == nil {
		t.Fatal("新增 delegate 应被拒绝")
	}

	delegating := testOptions()
	delegating.Delegate = true
	delegatingParent := mustGrant(t, delegating)
	if _, err := Attenuate(delegatingParent, child); err != nil {
		t.Fatalf("保留 delegate 不应失败: %v", err)
	}

	inconsistent := testOptions()
	inconsistent.Kinds = append(inconsistent.Kinds, KindDelegate)
	if _, err := Grant(inconsistent); err == nil {
		t.Fatal("请求 delegate 种类但 Delegate=false 应被拒绝")
	}
}

func TestAttenuateRejectsBudgetWidening(t *testing.T) {
	parent := mustGrant(t, testOptions())
	cases := []struct {
		name   string
		mutate func(*Options)
	}{
		{"larger bytes", func(o *Options) { o.MaxBytes = 2048 }},
		{"unlimited bytes", func(o *Options) { o.MaxBytes = -1 }},
		{"larger atoms", func(o *Options) { o.MaxAtoms = 32 }},
		{"unlimited atoms", func(o *Options) { o.MaxAtoms = -1 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := testOptions()
			tc.mutate(&opts)
			child := mustGrant(t, opts)
			if _, err := Attenuate(parent, child); err == nil {
				t.Fatalf("预算变宽 %s 应被拒绝", tc.name)
			}
		})
	}

	opts := testOptions()
	opts.MaxBytes = 100
	opts.MaxAtoms = 4
	child := mustGrant(t, opts)
	if _, err := Attenuate(parent, child); err != nil {
		t.Fatalf("收紧预算不应失败: %v", err)
	}
}

func TestAttenuateRejectsRightsOrKindsWidening(t *testing.T) {
	parent := mustGrant(t, testOptions())
	cases := []struct {
		name   string
		mutate func(*Options)
	}{
		{"read wildcard", func(o *Options) { o.Read = []string{"**"} }},
		{"write outside", func(o *Options) { o.Write = []string{"src/**", "lib/**"} }},
		{"exec extra", func(o *Options) { o.Exec = []string{"go", "git", "sh"} }},
		{"net on", func(o *Options) { o.Net = true }},
		{"kind extra", func(o *Options) { o.Kinds = append(o.Kinds, KindConfigure) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := testOptions()
			tc.mutate(&opts)
			child := mustGrant(t, opts)
			if _, err := Attenuate(parent, child); err == nil {
				t.Fatalf("%s 应被拒绝", tc.name)
			}
		})
	}
}

func TestReadOnlyCapabilityRejectsWriteAndExecute(t *testing.T) {
	capability := mustGrant(t, Options{
		Options: auth.Options{Read: []string{"**"}},
		Kinds:   []Kind{KindRead},
	})
	if err := capability.Allows(KindRead, Scope{}); err != nil {
		t.Fatalf("读权限应被允许: %v", err)
	}
	if err := capability.Allows(KindWrite, Scope{}); err == nil {
		t.Fatal("只读能力不该允许 write 种类")
	}
	if err := capability.Allows(KindExecute, Scope{}); err == nil {
		t.Fatal("只读能力不该允许 execute 种类")
	}
	if err := capability.Allows(KindDelegate, Scope{}); err == nil {
		t.Fatal("只读能力不该允许 delegate 种类")
	}
	if err := capability.AllowsRead("notes.txt"); err != nil {
		t.Fatalf("AllowsRead: %v", err)
	}
	if err := capability.AllowsWrite("notes.txt"); err == nil {
		t.Fatal("只读能力不该允许写")
	}
	if err := capability.AllowsExec("sh"); err == nil {
		t.Fatal("只读能力不该允许执行")
	}
}

func TestAllowsChecksScopeAndKind(t *testing.T) {
	capability := mustGrant(t, testOptions())
	if err := capability.Allows(KindRead, Scope{}); err == nil {
		t.Fatal("请求空范围（全工作区）应被拒绝")
	}
	if err := capability.Allows(KindRead, Scope{
		WorkspaceID: "ws-1", PathPrefix: "src/pkg", SessionID: "sess-1", ConfigurationID: "cfg-1",
	}); err != nil {
		t.Fatalf("范围收窄应被允许: %v", err)
	}
	if err := capability.Allows(KindRead, Scope{
		WorkspaceID: "ws-2", PathPrefix: "src", SessionID: "sess-1", ConfigurationID: "cfg-1",
	}); err == nil {
		t.Fatal("另一个 workspace 应被拒绝")
	}
	if err := capability.Allows(KindConfigure, Scope{
		WorkspaceID: "ws-1", PathPrefix: "src", SessionID: "sess-1", ConfigurationID: "cfg-1",
	}); err == nil {
		t.Fatal("没有 configure 种类应被拒绝")
	}
	if err := capability.Allows(Kind("root"), Scope{}); err == nil {
		t.Fatal("未知种类应被拒绝")
	}
}

func TestDigestIsStableAndSemantic(t *testing.T) {
	first := mustGrant(t, testOptions())
	second := mustGrant(t, testOptions())
	digest := first.Digest()
	if len(digest) != 64 {
		t.Fatalf("摘要长度 = %d，想要 64", len(digest))
	}
	if _, err := hex.DecodeString(digest); err != nil {
		t.Fatalf("摘要不是十六进制: %v", err)
	}
	if digest != second.Digest() {
		t.Fatal("相同语义的能力摘要应相同")
	}

	reordered := testOptions()
	reordered.Kinds = []Kind{KindExecute, KindRead, KindWrite}
	reordered.Read = []string{"src/**"}
	if got := mustGrant(t, reordered).Digest(); got != digest {
		t.Fatal("种类顺序不应改变摘要")
	}
	reorderedRights := testOptions()
	reorderedRights.Read = []string{"src/**"}
	reorderedRights.Write = []string{"src/**"}
	if got := mustGrant(t, reorderedRights).Digest(); got != digest {
		t.Fatal("路径模式顺序不应改变摘要")
	}

	changes := []struct {
		name   string
		mutate func(*Options)
	}{
		{"path", func(o *Options) { o.Scope.PathPrefix = "src/pkg" }},
		{"workspace", func(o *Options) { o.Scope.WorkspaceID = "ws-2" }},
		{"session", func(o *Options) { o.Scope.SessionID = "sess-2" }},
		{"configuration", func(o *Options) { o.Scope.ConfigurationID = "cfg-2" }},
		{"delegate", func(o *Options) { o.Delegate = true }},
		{"budget", func(o *Options) { o.MaxBytes = 1 }},
		{"kinds", func(o *Options) { o.Kinds = []Kind{KindRead} }},
	}
	for _, tc := range changes {
		t.Run(tc.name, func(t *testing.T) {
			opts := testOptions()
			tc.mutate(&opts)
			if got := mustGrant(t, opts).Digest(); got == digest {
				t.Fatalf("%s 改变后摘要应不同", tc.name)
			}
		})
	}
}

func TestNoCredentialsField(t *testing.T) {
	forbidden := []string{"credential", "secret", "password", "token", "apikey", "api_key"}
	types := []reflect.Type{
		reflect.TypeOf(Capability{}),
		reflect.TypeOf(Options{}),
		reflect.TypeOf(Scope{}),
	}
	for _, typ := range types {
		for i := 0; i < typ.NumField(); i++ {
			name := strings.ToLower(typ.Field(i).Name)
			for _, word := range forbidden {
				if strings.Contains(name, word) {
					t.Fatalf("%s 含凭据字段 %q", typ.Name(), typ.Field(i).Name)
				}
			}
		}
	}
}

func kindSet(kinds []Kind) map[Kind]bool {
	set := make(map[Kind]bool, len(kinds))
	for _, kind := range kinds {
		set[kind] = true
	}
	return set
}

func TestNarrowRebindsChildSession(t *testing.T) {
	parent := mustGrant(t, testOptions())
	child, err := parent.Narrow("sess-child", false)
	if err != nil {
		t.Fatalf("Narrow: %v", err)
	}
	if child.Scope().SessionID != "sess-child" {
		t.Fatalf("子会话 = %q，想要 sess-child", child.Scope().SessionID)
	}
	if child.Scope().WorkspaceID != parent.Scope().WorkspaceID ||
		child.Scope().PathPrefix != parent.Scope().PathPrefix ||
		child.Scope().ConfigurationID != parent.Scope().ConfigurationID {
		t.Fatalf("会话之外的作用域被改动：父 %+v，子 %+v", parent.Scope(), child.Scope())
	}
	if parent.Scope().SessionID != "sess-1" {
		t.Fatalf("Narrow 改动了父能力：%q", parent.Scope().SessionID)
	}
	if child.Digest() == parent.Digest() {
		t.Fatal("换绑子会话后摘要应不同")
	}
	if len(child.Kinds()) != len(parent.Kinds()) {
		t.Fatalf("未请求去掉 delegate 时种类应保持不变：父 %v，子 %v", parent.Kinds(), child.Kinds())
	}
}

func TestNarrowRemovesDelegate(t *testing.T) {
	opts := testOptions()
	opts.Delegate = true
	parent := mustGrant(t, opts)
	child, err := parent.Narrow("sess-child", false)
	if err != nil {
		t.Fatalf("Narrow: %v", err)
	}
	if child.Delegate() {
		t.Fatal("delegate=false 时子能力不该仍可委派")
	}
	if kindSet(child.Kinds())[KindDelegate] {
		t.Fatalf("delegate=false 时子能力仍含 delegate 种类：%v", child.Kinds())
	}
	if err := child.Allows(KindDelegate, Scope{SessionID: "sess-child"}); err == nil {
		t.Fatal("去掉 delegate 后 Allows 不该放行委派")
	}
	if !parent.Delegate() || !kindSet(parent.Kinds())[KindDelegate] {
		t.Fatal("Narrow 改动了父能力的 delegate")
	}

	kept, err := parent.Narrow("sess-other", true)
	if err != nil {
		t.Fatalf("保留 delegate 的 Narrow: %v", err)
	}
	if !kept.Delegate() || !kindSet(kept.Kinds())[KindDelegate] {
		t.Fatalf("delegate=true 时子能力应保留委派：%v", kept.Kinds())
	}
	if err := kept.Allows(KindDelegate, Scope{
		WorkspaceID: "ws-1", PathPrefix: "src",
		SessionID: "sess-other", ConfigurationID: "cfg-1",
	}); err != nil {
		t.Fatalf("保留 delegate 后应可委派: %v", err)
	}
}

func TestNarrowRejectsWidening(t *testing.T) {
	parent := mustGrant(t, testOptions())
	if _, err := parent.Narrow("sess-child", true); err == nil {
		t.Fatal("父能力没有 delegate 时子能力不能新增")
	}
	if _, err := parent.Narrow("", false); err == nil {
		t.Fatal("空子会话会退化成全会话范围，应被拒绝")
	}
	if _, err := parent.Narrow("sess\x00child", false); err == nil {
		t.Fatal("含控制字符的会话标识应被拒绝")
	}

	unbound, err := Grant(Options{
		Options: auth.Options{Read: []string{"src/**"}, MaxBytes: 1024, MaxAtoms: 16},
		Kinds:   []Kind{KindRead},
	})
	if err != nil {
		t.Fatalf("造无会话父能力：%v", err)
	}
	if _, err := unbound.Narrow("", false); err == nil {
		t.Fatal("无会话父能力也不能窄化成无会话子能力")
	}
	bound, err := unbound.Narrow("sess-child", false)
	if err != nil {
		t.Fatalf("无会话父能力绑定子会话应允许: %v", err)
	}
	if bound.Scope().SessionID != "sess-child" {
		t.Fatalf("绑定后的会话 = %q", bound.Scope().SessionID)
	}
}

func TestNarrowKeepsPathAndAuthRights(t *testing.T) {
	parent := mustGrant(t, testOptions())
	child, err := parent.Narrow("sess-child", false)
	if err != nil {
		t.Fatalf("Narrow: %v", err)
	}
	if err := child.AllowsRead("src/pkg/main.go"); err != nil {
		t.Fatalf("子能力应保留父能力的读权限: %v", err)
	}
	if err := child.AllowsRead("lib/main.go"); err == nil {
		t.Fatal("子能力不该读到父路径范围之外")
	}
	if err := child.AllowsWrite("src/pkg/main.go"); err != nil {
		t.Fatalf("子能力应保留父能力的写权限: %v", err)
	}
	if err := child.AllowsWrite("lib/main.go"); err == nil {
		t.Fatal("子能力不该写到父路径范围之外")
	}
	if err := child.AllowsExec("go"); err != nil {
		t.Fatalf("子能力应保留父能力的执行权限: %v", err)
	}
	if err := child.AllowsExec("sh"); err == nil {
		t.Fatal("子能力不该拿到父能力没有的执行程序")
	}
	for kind := range kindSet(child.Kinds()) {
		if !kindSet(parent.Kinds())[kind] {
			t.Fatalf("子能力新增了父能力没有的种类 %q", kind)
		}
	}
}

func TestGrantValidatesInput(t *testing.T) {
	if _, err := Grant(Options{Kinds: []Kind{Kind("root")}}); err == nil {
		t.Fatal("未知种类应被拒绝")
	}
	opts := testOptions()
	opts.Scope.PathPrefix = "/src"
	if _, err := Grant(opts); err == nil {
		t.Fatal("绝对路径前缀应被拒绝")
	}
	opts = testOptions()
	opts.Scope.PathPrefix = "src/../lib"
	if _, err := Grant(opts); err == nil {
		t.Fatal("含 .. 的路径前缀应被拒绝")
	}
	opts = testOptions()
	opts.Scope.PathPrefix = "src/"
	if _, err := Grant(opts); err != nil {
		t.Fatalf("尾随斜杠应被规范化: %v", err)
	}
}
