package executor

import (
	"strings"
	"testing"

	"reassay/auth"
	"reassay/perm"
)

func readOnlyCapability(t *testing.T) perm.Capability {
	t.Helper()
	capability, err := perm.Grant(perm.Options{
		Kinds: []perm.Kind{perm.KindRead},
		Options: auth.Options{
			Read: []string{"**"}, MaxBytes: -1, MaxAtoms: -1,
		},
	})
	if err != nil {
		t.Fatalf("造只读能力：%v", err)
	}
	return capability
}

func pathScopedCapability(t *testing.T) perm.Capability {
	t.Helper()
	capability, err := perm.Grant(perm.Options{
		Scope: perm.Scope{PathPrefix: "src"},
		Kinds: []perm.Kind{perm.KindWrite, perm.KindExecute},
		Options: auth.Options{
			Write: []string{"src/**"}, MaxBytes: -1, MaxAtoms: -1,
		},
	})
	if err != nil {
		t.Fatalf("造路径范围能力：%v", err)
	}
	return capability
}

func TestLocalCapabilityCanDelegate(t *testing.T) {
	capability, err := localCapability("s1")
	if err != nil {
		t.Fatalf("造默认能力：%v", err)
	}
	if !capability.Delegate() {
		t.Fatal("根本地能力应可委派")
	}
	delegate := false
	for _, kind := range capability.Kinds() {
		if kind == perm.KindDelegate {
			delegate = true
		}
	}
	if !delegate {
		t.Fatalf("根本地能力应含 delegate 种类：%v", capability.Kinds())
	}
	if err := capability.Allows(perm.KindDelegate, perm.Scope{SessionID: "s1"}); err != nil {
		t.Fatalf("根本地能力在本会话内应放行委派: %v", err)
	}
	if err := capability.Allows(perm.KindDelegate, perm.Scope{SessionID: "s2"}); err == nil {
		t.Fatal("根本地能力不该放行别的会话")
	}
}

func TestConfiguredCapabilitySemanticsUnchanged(t *testing.T) {
	capability := readOnlyCapability(t)
	e := &Executor{capability: &capability}
	got, err := e.Capability("s1")
	if err != nil {
		t.Fatalf("取静态能力：%v", err)
	}
	if got.Digest() != capability.Digest() {
		t.Fatal("静态能力被改动")
	}
	if got.Delegate() {
		t.Fatal("静态能力不应凭空获得 delegate")
	}
}

func TestPlanDeniesWriteWithoutPermission(t *testing.T) {
	op, err := (&Executor{}).plan(readOnlyCapability(t), "s1", Call{
		ID: "call-write", Name: "write",
		Arguments: `{"path":"a.txt","content":"hacked\n"}`,
	})
	if err == nil || !op.Denied {
		t.Fatalf("只读能力下的写没被拒：op=%+v err=%v", op, err)
	}
	if !strings.Contains(op.Reason, "写权限") {
		t.Fatalf("拒绝理由 = %q", op.Reason)
	}
}

func TestPlanPathScopedBashWriteIsDenied(t *testing.T) {
	op, err := (&Executor{}).plan(pathScopedCapability(t), "s1", Call{
		ID: "call-scoped", Name: "bash",
		Arguments: `{"command":"echo hi > src/a.txt"}`,
	})
	if err == nil || !op.Denied {
		t.Fatalf("路径范围内的 bash 写没被拒：op=%+v err=%v", op, err)
	}
	if !op.Writes || !strings.Contains(op.Reason, "作用域") {
		t.Fatalf("拒绝理由没说明写路径作用域：%+v", op)
	}
}

func TestPlanAllowsDefaultWrite(t *testing.T) {
	capability, err := localCapability("s1")
	if err != nil {
		t.Fatalf("造默认能力：%v", err)
	}
	op, err := (&Executor{}).plan(capability, "s1", Call{
		ID: "call-write", Name: "write",
		Arguments: `{"path":"a.txt","content":"two\n"}`,
	})
	if err != nil || op.Denied {
		t.Fatalf("默认能力该允许写：op=%+v err=%v", op, err)
	}
	if op.Kind != "write" || op.Path != "a.txt" || op.Reversibility != "reversible" {
		t.Fatalf("写计划 = %+v", op)
	}
}
