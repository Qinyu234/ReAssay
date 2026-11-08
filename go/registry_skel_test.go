package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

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
	err := r.RegisterUser(Manifest{ID: "dsh.atomic.read@v1", Store: "user", Body: Body{Kind: "atomic"}})
	if err == nil {
		t.Fatal("expected conflict error when user overrides a pre manifest")
	}
	if err := r.RegisterUser(Manifest{ID: "app.my@v1", Store: "user", Body: Body{Kind: "atomic"}}); err != nil {
		t.Fatalf("first user register should succeed: %v", err)
	}
	if err := r.RegisterUser(Manifest{ID: "app.my@v1", Store: "user", Body: Body{Kind: "atomic"}}); err == nil {
		t.Fatal("second user register of same id should fail (append-only)")
	}
	if _, err := r.Lookup("dsh.atomic.read@v1"); err != nil {
		t.Fatalf("pre lookup should work: %v", err)
	}
	if _, err := r.Lookup("app.my@v1"); err != nil {
		t.Fatalf("user lookup should work: %v", err)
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

func TestInheritanceNarrowing(t *testing.T) {
	r := seedRegistry()

	if err := r.ValidateInheritance(Manifest{ID: "root", Body: Body{Kind: "atomic"}}); err != nil {
		t.Fatalf("root (no inherits_from) must pass: %v", err)
	}

	parent := Manifest{
		ID: "app.parent@v1", Store: "user", ContractVersion: "1.0.0",
		Caps: []string{"dsh.atomic.read@v1", "dsh.atomic.model_call@v1"},
		Body: Body{Kind: "atomic"},
	}
	if err := r.RegisterUser(parent); err != nil {
		t.Fatalf("register parent: %v", err)
	}

	if err := r.ValidateInheritance(Manifest{
		ID: "app.child@v1", Store: "user", InheritsFrom: "app.parent@v1",
		Caps: []string{"dsh.atomic.read@v1"},
		Body: Body{Kind: "atomic"},
	}); err != nil {
		t.Fatalf("child subset of parent caps must pass: %v", err)
	}

	if err := r.ValidateInheritance(Manifest{
		ID: "app.wide@v1", Store: "user", InheritsFrom: "app.parent@v1",
		Caps: []string{"dsh.atomic.read@v1", "dsh.atomic.NOPE@v1"},
		Body: Body{Kind: "atomic"},
	}); err == nil {
		t.Fatal("child exceeding parent caps must fail")
	}

	if err := r.ValidateInheritance(Manifest{
		ID: "app.t3@v1", Store: "user", InheritsFrom: "app.parent@v1",
		Body: Body{Kind: "event_template", Channel: "external", Effect: "api_call", Target: "dsh.effect.git_push@v1"},
	}); err == nil {
		t.Fatal("T3 child targeting cap outside parent scope must fail")
	}

	if err := r.ValidateInheritance(Manifest{
		ID: "app.t3b@v1", Store: "user", InheritsFrom: "app.parent@v1",
		Body: Body{Kind: "event_template", Channel: "external", Effect: "api_call", Target: "dsh.atomic.model_call@v1"},
	}); err != nil {
		t.Fatalf("T3 child targeting cap within parent scope must pass: %v", err)
	}

	if err := r.ValidateInheritance(Manifest{
		ID: "app.ghost@v1", Store: "user", InheritsFrom: "app.missing@v1",
		Body: Body{Kind: "atomic"},
	}); err == nil {
		t.Fatal("inherits_from pointing to unknown parent must fail")
	}
}

func registerEmitChain(t *testing.T, r *Registry, t3ID, authConfirm, authRef string) {
	t.Helper()
	if err := r.RegisterUser(Manifest{
		ID: t3ID, Store: "user", ContractVersion: "1.0.0",
		Body: Body{Kind: "event_template", Channel: "external", Effect: "api_call",
			Target: "dsh.atomic.model_call@v1", AuthRef: authRef, AuthConfirm: authConfirm},
	}); err != nil {
		t.Fatalf("register t3: %v", err)
	}
}
func TestEmissionL0CeilingBlocksExternalWithoutCredential(t *testing.T) {
	r := seedRegistry()
	t3 := "app.t3noauth@v1"
	registerEmitChain(t, r, t3, "preauthorized", "")
	_, d, err := r.EmitTemplate(t3, Settings{}, false)
	if err != nil {
		t.Fatalf("emit should return a decision, not error: %v", err)
	}
	if d.Level != "L0" || d.Permit {
		t.Fatalf("external effect without credential must be L0-denied, got %+v", d)
	}
}
func TestEmissionBreakingLoosensL0(t *testing.T) {
	r := seedRegistry()
	t3 := "app.t3noauth@v1"
	registerEmitChain(t, r, t3, "preauthorized", "")
	_, d, err := r.EmitTemplate(t3, Settings{}, true)
	if err != nil {
		t.Fatalf("emit with breaking should not error: %v", err)
	}
	if d.Level != "breaking" || !d.Permit {
		t.Fatalf("breaking must loosen the L0 ceiling, got %+v", d)
	}
}
func TestEmissionL1SettingsVetoOverridesL2(t *testing.T) {
	r := seedRegistry()
	t3 := "app.t3ok@v1"
	registerEmitChain(t, r, t3, "preauthorized", "did:key:zUserA")

	_, d, err := r.EmitTemplate(t3, Settings{}, false)
	if err != nil {
		t.Fatalf("emit without L1 veto should not error: %v", err)
	}
	if !d.Permit {
		t.Fatalf("without L1 veto, L2 pre-authorized must emit, got %+v", d)
	}

	_, d, err = r.EmitTemplate(t3, Settings{ExternalVeto: []string{t3}}, false)
	if err != nil {
		t.Fatalf("emit with L1 veto should not error: %v", err)
	}
	if d.Permit || d.Level != "L1" {
		t.Fatalf("L1 settings veto must override L2 always-allow, got %+v", d)
	}
}
func TestRegistryFilter(t *testing.T) {
	r := seedRegistry()
	if err := r.RegisterUser(Manifest{ID: "app.alpha@v1", Store: "user", ContractVersion: "1.0.0", Body: Body{Kind: "atomic", Abstraction: "fetch news"}}); err != nil {
		t.Fatal(err)
	}
	if err := r.RegisterUser(Manifest{ID: "app.beta@v1", Store: "user", ContractVersion: "1.0.0", Body: Body{Kind: "event_template", Abstraction: "summarise"}}); err != nil {
		t.Fatal(err)
	}

	if got := r.Filter("", "", ""); len(got) != 5 {
		t.Fatalf("no filter returns all (3 pre + 2 user), got %d", len(got))
	}
	if got := r.Filter("news", "", ""); len(got) != 1 {
		t.Fatalf("q=news matches only app.alpha, got %d", len(got))
	}
	if got := r.Filter("", "T3", ""); len(got) != 2 {
		t.Fatalf("tier=T3 matches the pre template and app.beta, got %d", len(got))
	}
	if got := r.Filter("", "", "user"); len(got) != 2 {
		t.Fatalf("store=user matches 2, got %d", len(got))
	}
	if got := r.Filter("nope", "T3", "pre"); len(got) != 0 {
		t.Fatalf("impossible combo returns 0, got %d", len(got))
	}
}

func TestRegistryTombstoneUser(t *testing.T) {
	r := seedRegistry()
	if err := r.RegisterUser(Manifest{ID: "app.alpha@v1", Store: "user", Body: Body{Kind: "atomic"}}); err != nil {
		t.Fatal(err)
	}
	if err := r.TombstoneUser("app.alpha@v1"); err != nil {
		t.Fatal(err)
	}
	m, ok := r.GetUser("app.alpha@v1")
	if !ok || !m.Tombstone {
		t.Fatal("tombstoned entry must remain with Tombstone=true")
	}
	if err := r.TombstoneUser("missing@v1"); err == nil {
		t.Fatal("tombstoning a non-user entry must fail")
	}
	all, _ := r.All()
	for _, x := range all {
		if x.ID == "app.alpha@v1" && !x.Tombstone {
			t.Fatal("All() must surface the tombstone flag")
		}
	}
}

func TestBumpVersion(t *testing.T) {
	cases := map[string]string{
		"app.tool@v1": "app.tool@v2",
		"app.tool@v9": "app.tool@v10",
		"app.tool":    "app.tool@v2",
		"app.tool@vX": "app.tool@vX@v2",
	}
	for in, want := range cases {
		if got := bumpVersion(in); got != want {
			t.Fatalf("bumpVersion(%q)=%q, want %q", in, got, want)
		}
	}
}

func TestRegistryConcurrentCommits(t *testing.T) {
	r := seedRegistry()
	const n = 64
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprintf("app.c%d@v1", i)
			if err := r.Commit(Manifest{ID: id, Store: "user", Body: Body{Kind: "atomic"}}, ""); err != nil {
				t.Errorf("commit %s: %v", id, err)
			}
		}(i)
	}
	wg.Wait()

	all, err := r.All()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != n+len(r.Filter("", "", "pre")) {
		t.Fatalf("concurrent commits lost or duplicated entries: got %d", len(all))
	}

	var wins atomic.Int32
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if r.Commit(Manifest{ID: "app.same@v1", Store: "user", Body: Body{Kind: "atomic"}}, "") == nil {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatalf("append-only invariant broke: %d commits won the same id", wins.Load())
	}
}

func TestRegistryCommitIsAtomicAcrossReaders(t *testing.T) {
	r := seedRegistry()
	const n = 32
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("app.e%d@v1", i)
		if err := r.Commit(Manifest{ID: id, Store: "user", Body: Body{Kind: "atomic"}}, ""); err != nil {
			t.Fatal(err)
		}
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			old := fmt.Sprintf("app.e%d@v1", i)
			m := Manifest{ID: fmt.Sprintf("app.e%d@v2", i), Store: "user", Supersedes: old, Body: Body{Kind: "atomic"}}
			if err := r.Commit(m, old); err != nil {
				t.Errorf("edit %s: %v", old, err)
			}
		}(i)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for k := 0; k < 4000; k++ {
			all, err := r.All()
			if err != nil {
				t.Errorf("All: %v", err)
				return
			}
			byID := make(map[string]Manifest, len(all))
			for _, m := range all {
				byID[m.ID] = m
			}
			for _, m := range all {
				if m.Supersedes == "" {
					continue
				}
				if old, ok := byID[m.Supersedes]; ok && !old.Tombstone {
					t.Errorf("torn commit: %s supersedes %s but old is not tombstoned", m.ID, m.Supersedes)
					return
				}
			}
		}
	}()
	close(start)
	wg.Wait()
}

func TestExternalChannelVariantsRequireCredential(t *testing.T) {
	for _, channel := range []string{"external", "EXTERNAL", " External ", "eXtErNaL"} {
		t.Run(channel, func(t *testing.T) {
			m := Manifest{ID: "app.noauth@v1", Body: Body{
				Kind: "event_template", Channel: channel, AuthConfirm: "preauthorized",
			}}
			d := decideEmission(m, Settings{}, false)
			if d.Permit || d.Level != "L0" {
				t.Fatalf("channel %q without auth_ref must hit the L0 ceiling, got %+v", channel, d)
			}
		})
	}
}

func TestBreakingWaivesL0ForChannelVariants(t *testing.T) {
	for _, channel := range []string{"external", "EXTERNAL", " External "} {
		t.Run(channel, func(t *testing.T) {
			m := Manifest{ID: "app.noauth@v1", Body: Body{
				Kind: "event_template", Channel: channel, AuthConfirm: "preauthorized",
			}}
			if d := decideEmission(m, Settings{}, true); !d.Permit {
				t.Fatalf("breaking must still waive L0 for %q, got %+v", channel, d)
			}
		})
	}
}

func TestLocalChannelStillPermittedWithoutCredential(t *testing.T) {
	m := Manifest{ID: "app.local@v1", Body: Body{
		Kind: "event_template", Channel: "local", AuthConfirm: "preauthorized",
	}}
	if d := decideEmission(m, Settings{}, false); !d.Permit {
		t.Fatalf("local fs_write must not require an external credential, got %+v", d)
	}
}
