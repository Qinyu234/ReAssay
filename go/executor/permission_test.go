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
		t.Fatalf("create read-only capability: %v", err)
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
		t.Fatalf("create path-scoped capability: %v", err)
	}
	return capability
}

func TestLocalCapabilityCanDelegate(t *testing.T) {
	capability, err := localCapability("s1")
	if err != nil {
		t.Fatalf("create default capability: %v", err)
	}
	if !capability.Delegate() {
		t.Fatal("the root local capability should be delegable")
	}
	delegate := false
	for _, kind := range capability.Kinds() {
		if kind == perm.KindDelegate {
			delegate = true
		}
	}
	if !delegate {
		t.Fatalf("the root local capability should include the delegate kind: %v", capability.Kinds())
	}
	if err := capability.Allows(perm.KindDelegate, perm.Scope{SessionID: "s1"}); err != nil {
		t.Fatalf("the root local capability should allow delegation within this session: %v", err)
	}
	if err := capability.Allows(perm.KindDelegate, perm.Scope{SessionID: "s2"}); err == nil {
		t.Fatal("the root local capability must not allow other sessions")
	}
}

func TestConfiguredCapabilitySemanticsUnchanged(t *testing.T) {
	capability := readOnlyCapability(t)
	e := &Executor{capability: &capability}
	got, err := e.Capability("s1")
	if err != nil {
		t.Fatalf("get static capability: %v", err)
	}
	if got.Digest() != capability.Digest() {
		t.Fatal("static capability was modified")
	}
	if got.Delegate() {
		t.Fatal("a static capability must not gain delegate out of nowhere")
	}
}

func TestPlanDeniesWriteWithoutPermission(t *testing.T) {
	op, err := (&Executor{}).plan(readOnlyCapability(t), "s1", Call{
		ID: "call-write", Name: "write",
		Arguments: `{"path":"a.txt","content":"hacked\n"}`,
	})
	if err == nil || !op.Denied {
		t.Fatalf("write under a read-only capability was not denied: op=%+v err=%v", op, err)
	}
	if !strings.Contains(op.Reason, "write permission") {
		t.Fatalf("denial reason = %q", op.Reason)
	}
}

func TestPlanPathScopedBashWriteIsDenied(t *testing.T) {
	op, err := (&Executor{}).plan(pathScopedCapability(t), "s1", Call{
		ID: "call-scoped", Name: "bash",
		Arguments: `{"command":"echo hi > src/a.txt"}`,
	})
	if err == nil || !op.Denied {
		t.Fatalf("path-scoped bash write was not denied: op=%+v err=%v", op, err)
	}
	if !op.Writes || !strings.Contains(op.Reason, "scope") {
		t.Fatalf("denial reason does not explain the write path scope: %+v", op)
	}
}

func TestPlanAllowsDefaultWrite(t *testing.T) {
	capability, err := localCapability("s1")
	if err != nil {
		t.Fatalf("create default capability: %v", err)
	}
	op, err := (&Executor{}).plan(capability, "s1", Call{
		ID: "call-write", Name: "write",
		Arguments: `{"path":"a.txt","content":"two\n"}`,
	})
	if err != nil || op.Denied {
		t.Fatalf("the default capability should allow writes: op=%+v err=%v", op, err)
	}
	if op.Kind != "write" || op.Path != "a.txt" || op.Reversibility != "reversible" {
		t.Fatalf("write plan = %+v", op)
	}
}
