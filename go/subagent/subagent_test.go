package subagent

import (
	"testing"

	"reassay/auth"
	"reassay/perm"
)

func parentCapability(t *testing.T, delegate bool) perm.Capability {
	t.Helper()
	capability, err := perm.Grant(perm.Options{
		Options: auth.Options{
			Read: []string{"src/**"}, Write: []string{"src/**"}, Exec: []string{"go"},
			MaxBytes: 1024, MaxAtoms: 16,
		},
		Scope: perm.Scope{
			WorkspaceID: "ws-1", PathPrefix: "src",
			SessionID: "sess-root", ConfigurationID: "cfg-1",
		},
		Kinds: []perm.Kind{
			perm.KindRead, perm.KindWrite, perm.KindExecute, perm.KindConfigure,
		},
		Delegate: delegate,
	})
	if err != nil {
		t.Fatalf("造父能力：%v", err)
	}
	return capability
}

func hasKind(capability perm.Capability, kind perm.Kind) bool {
	for _, existing := range capability.Kinds() {
		if existing == kind {
			return true
		}
	}
	return false
}

func TestAttenuateBindsChildSession(t *testing.T) {
	parent := parentCapability(t, true)
	child, err := Attenuate(parent, "sess-child", true)
	if err != nil {
		t.Fatalf("Attenuate: %v", err)
	}
	if child.Scope().SessionID != "sess-child" {
		t.Fatalf("子会话 = %q，想要 sess-child", child.Scope().SessionID)
	}
	if child.Scope().PathPrefix != "src" || child.Scope().WorkspaceID != "ws-1" ||
		child.Scope().ConfigurationID != "cfg-1" {
		t.Fatalf("子能力作用域被改动：%+v", child.Scope())
	}
	if parent.Scope().SessionID != "sess-root" {
		t.Fatalf("Attenuate 改动了父能力：%q", parent.Scope().SessionID)
	}
	if child.Digest() == parent.Digest() {
		t.Fatal("子能力摘要应与父能力不同")
	}
}

func TestAttenuateRemovesDelegate(t *testing.T) {
	parent := parentCapability(t, true)
	child, err := Attenuate(parent, "sess-child", false)
	if err != nil {
		t.Fatalf("Attenuate: %v", err)
	}
	if child.Delegate() || hasKind(child, perm.KindDelegate) {
		t.Fatalf("delegate=false 时子能力仍可委派：%v，%v", child.Delegate(), child.Kinds())
	}
	if err := child.Allows(perm.KindDelegate, perm.Scope{SessionID: "sess-child"}); err == nil {
		t.Fatal("去掉 delegate 后仍放行委派")
	}
	if !parent.Delegate() || !hasKind(parent, perm.KindDelegate) {
		t.Fatal("Attenuate 改动了父能力的 delegate")
	}

	kept, err := Attenuate(parent, "sess-child", true)
	if err != nil {
		t.Fatalf("Attenuate 保留 delegate: %v", err)
	}
	if !kept.Delegate() || !hasKind(kept, perm.KindDelegate) {
		t.Fatal("delegate=true 时子能力应保留委派")
	}
	if err := kept.Allows(perm.KindDelegate, perm.Scope{
		WorkspaceID: "ws-1", PathPrefix: "src",
		SessionID: "sess-child", ConfigurationID: "cfg-1",
	}); err != nil {
		t.Fatalf("保留 delegate 后应可委派: %v", err)
	}
}

func TestAttenuateRejectsParentWithoutDelegate(t *testing.T) {
	parent := parentCapability(t, false)
	if _, err := Attenuate(parent, "sess-child", true); err == nil {
		t.Fatal("父能力没有 delegate 时应拒绝")
	}
	if _, err := Attenuate(parent, "sess-child", false); err == nil {
		t.Fatal("父能力没有 delegate 时不应派生任何子能力")
	}
}

func TestAttenuateRejectsEmptyChildSession(t *testing.T) {
	parent := parentCapability(t, true)
	if _, err := Attenuate(parent, "", true); err == nil {
		t.Fatal("空子会话应被拒绝")
	}
}

func TestAttenuateDoesNotWidenPathOrAuth(t *testing.T) {
	parent := parentCapability(t, true)
	child, err := Attenuate(parent, "sess-child", false)
	if err != nil {
		t.Fatalf("Attenuate: %v", err)
	}
	if err := child.AllowsRead("src/pkg/main.go"); err != nil {
		t.Fatalf("子能力应保留父读权限: %v", err)
	}
	if err := child.AllowsRead("lib/main.go"); err == nil {
		t.Fatal("子能力读到了父路径范围之外")
	}
	if err := child.AllowsWrite("src/pkg/main.go"); err != nil {
		t.Fatalf("子能力应保留父写权限: %v", err)
	}
	if err := child.AllowsWrite("lib/main.go"); err == nil {
		t.Fatal("子能力写到了父路径范围之外")
	}
	if err := child.AllowsExec("go"); err != nil {
		t.Fatalf("子能力应保留父执行权限: %v", err)
	}
	if err := child.AllowsExec("sh"); err == nil {
		t.Fatal("子能力拿到了父能力没有的执行程序")
	}
	for _, kind := range child.Kinds() {
		if !hasKind(parent, kind) {
			t.Fatalf("子能力新增了父能力没有的种类 %q", kind)
		}
	}
}

func TestCheckDepth(t *testing.T) {
	if DefaultMaxDepth != 2 {
		t.Fatalf("DefaultMaxDepth = %d，想要 2", DefaultMaxDepth)
	}
	cases := []struct {
		name        string
		parentDepth int
		maxDepth    int
		wantErr     bool
	}{
		{"root can spawn", 0, DefaultMaxDepth, false},
		{"child can spawn", 1, DefaultMaxDepth, false},
		{"grandchild cannot spawn", 2, DefaultMaxDepth, true},
		{"beyond limit cannot spawn", 3, DefaultMaxDepth, true},
		{"negative parent depth", -1, DefaultMaxDepth, true},
		{"negative max depth", 0, -1, true},
		{"zero max depth", 0, 0, true},
		{"custom limit allows", 1, 3, false},
		{"custom limit blocks", 3, 3, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckDepth(tc.parentDepth, tc.maxDepth)
			if tc.wantErr && err == nil {
				t.Fatalf("CheckDepth(%d, %d) 应报错", tc.parentDepth, tc.maxDepth)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("CheckDepth(%d, %d) 不应报错: %v", tc.parentDepth, tc.maxDepth, err)
			}
		})
	}
}
