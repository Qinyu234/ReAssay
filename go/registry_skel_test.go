package main

import "testing"

// 最小门控：只有带 "ok" 前缀的 auth_ref 放行。
type stubGate struct{ allow map[string]bool }

func (g stubGate) PermitIO(_, authRef string) bool { return g.allow[authRef] }

func seedRegistry() *Registry {
	r := NewRegistry()
	r.RegisterPre(Manifest{
		ID: "dsh.atomic.read@v1", Store: "pre", ContractVersion: "1.0.0",
		Body: Body{Kind: "atomic", IO: &IOSchema{Type: "object"}},
	})
	r.RegisterPre(Manifest{
		ID: "dsh.atomic.model_call@v1", Store: "pre", ContractVersion: "1.0.0",
		Body: Body{Kind: "atomic", IO: &IOSchema{Type: "object"}},
	})
	r.RegisterPre(Manifest{
		ID: "dsh.effect.git_push@v1", Store: "pre", ContractVersion: "1.0.0",
		Body: Body{Kind: "event_template", Channel: "external", Effect: "git_push", Target: "dsh.atomic.model_call@v1", AuthRef: "did:key:zUserA"},
	})
	return r
}

func TestRegistryPreUserConflictRejected(t *testing.T) {
	r := seedRegistry()
	// 用户试图覆盖 pre 同名项 —— 必须报错，绝不静默替换。
	err := r.RegisterUser(Manifest{ID: "dsh.atomic.read@v1", Store: "user", Body: Body{Kind: "atomic"}})
	if err == nil {
		t.Fatal("expected conflict error when user overrides a pre manifest")
	}
	// 同名 user 二次注册 —— append-only，拒绝覆盖。
	if err := r.RegisterUser(Manifest{ID: "app.my@v1", Store: "user", Body: Body{Kind: "atomic"}}); err != nil {
		t.Fatalf("first user register should succeed: %v", err)
	}
	if err := r.RegisterUser(Manifest{ID: "app.my@v1", Store: "user", Body: Body{Kind: "atomic"}}); err == nil {
		t.Fatal("second user register of same id should fail (append-only)")
	}
	// 合并视图：pre ∪ user 解析正常。
	if _, err := r.Lookup("dsh.atomic.read@v1"); err != nil {
		t.Fatalf("pre lookup should work: %v", err)
	}
	if _, err := r.Lookup("app.my@v1"); err != nil {
		t.Fatalf("user lookup should work: %v", err)
	}
}

func TestT1TypeRestrictionRejectsUnknownRef(t *testing.T) {
	r := seedRegistry()
	// T1 组合引用了一个未注册的能力 —— 类型限制应在执行期拒绝。
	r.RegisterUser(Manifest{
		ID: "app.flow@v1", Store: "user", ContractVersion: "1.0.0",
		Body: Body{Kind: "composite", Graph: []Node{
			{Ref: "dsh.atomic.read@v1", Out: "a"},
			{Ref: "dsh.atomic.NOPE@v1", Out: "b"}, // 未知
		}},
	})
	_, _, err := r.RunComposite("app.flow@v1", stubGate{})
	if err == nil {
		t.Fatal("expected type-restriction failure on unknown ref")
	}
}

func TestT1AOPDenyAbortsPath(t *testing.T) {
	r := seedRegistry()
	r.RegisterUser(Manifest{
		ID: "app.io@v1", Store: "user", ContractVersion: "1.0.0",
		Body: Body{Kind: "composite", Graph: []Node{
			{Ref: "dsh.atomic.read@v1", Out: "a", IsIO: true, Auth: "bad"}, // 会被拒
			{Ref: "dsh.effect.git_push@v1", Out: "b"},                       // 不应被发射
		}},
	})
	emitted, denies, err := r.RunComposite("app.io@v1", stubGate{allow: map[string]bool{"bad": false}})
	if err != nil {
		t.Fatalf("composite should parse; got %v", err)
	}
	if len(denies) != 1 {
		t.Fatalf("expected 1 deny event, got %d", len(denies))
	}
	if len(emitted) != 0 {
		t.Fatalf("denied I/O must not emit T3 effect, got %d", len(emitted))
	}
}

func TestT3ReplayScopeConditional(t *testing.T) {
	events := []EmitEvent{{Template: "dsh.effect.git_push@v1", Channel: "external", Scope: "task"}}

	replayed, recorded := Replay(events, "task")
	if len(replayed) != 0 || len(recorded) != 1 {
		t.Fatalf("task scope: T3 must NOT replay (got replayed=%d recorded=%d)", len(replayed), len(recorded))
	}

	replayed, recorded = Replay(events, "nontask")
	if len(replayed) != 1 || len(recorded) != 0 {
		t.Fatalf("nontask scope: T3 must replay (got replayed=%d recorded=%d)", len(replayed), len(recorded))
	}
}
