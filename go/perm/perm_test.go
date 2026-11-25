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
		t.Fatalf("path scope = %q, want src/pkg", narrowed.Scope().PathPrefix)
	}
	if err := narrowed.AllowsRead("src/pkg/main.go"); err != nil {
		t.Fatalf("should be readable after narrowing: %v", err)
	}
	if err := narrowed.AllowsRead("src/other/main.go"); err == nil {
		t.Fatal("should not read files outside the path scope after narrowing")
	}
	if narrowed.Digest() == parent.Digest() {
		t.Fatal("the narrowed digest should differ from the parent capability")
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
				t.Fatalf("widening the scope via %s should be rejected", tc.name)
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
		t.Fatal("adding delegate should be rejected")
	}

	delegating := testOptions()
	delegating.Delegate = true
	delegatingParent := mustGrant(t, delegating)
	if _, err := Attenuate(delegatingParent, child); err != nil {
		t.Fatalf("keeping delegate should not fail: %v", err)
	}

	inconsistent := testOptions()
	inconsistent.Kinds = append(inconsistent.Kinds, KindDelegate)
	if _, err := Grant(inconsistent); err == nil {
		t.Fatal("requesting the delegate kind with Delegate=false should be rejected")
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
				t.Fatalf("widening the budget via %s should be rejected", tc.name)
			}
		})
	}

	opts := testOptions()
	opts.MaxBytes = 100
	opts.MaxAtoms = 4
	child := mustGrant(t, opts)
	if _, err := Attenuate(parent, child); err != nil {
		t.Fatalf("tightening the budget should not fail: %v", err)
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
				t.Fatalf("%s should be rejected", tc.name)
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
		t.Fatalf("read permission should be allowed: %v", err)
	}
	if err := capability.Allows(KindWrite, Scope{}); err == nil {
		t.Fatal("a read-only capability should not allow the write kind")
	}
	if err := capability.Allows(KindExecute, Scope{}); err == nil {
		t.Fatal("a read-only capability should not allow the execute kind")
	}
	if err := capability.Allows(KindDelegate, Scope{}); err == nil {
		t.Fatal("a read-only capability should not allow the delegate kind")
	}
	if err := capability.AllowsRead("notes.txt"); err != nil {
		t.Fatalf("AllowsRead: %v", err)
	}
	if err := capability.AllowsWrite("notes.txt"); err == nil {
		t.Fatal("a read-only capability should not allow writes")
	}
	if err := capability.AllowsExec("sh"); err == nil {
		t.Fatal("a read-only capability should not allow execution")
	}
}

func TestAllowsChecksScopeAndKind(t *testing.T) {
	capability := mustGrant(t, testOptions())
	if err := capability.Allows(KindRead, Scope{}); err == nil {
		t.Fatal("requesting an empty scope (the whole workspace) should be rejected")
	}
	if err := capability.Allows(KindRead, Scope{
		WorkspaceID: "ws-1", PathPrefix: "src/pkg", SessionID: "sess-1", ConfigurationID: "cfg-1",
	}); err != nil {
		t.Fatalf("narrowing the scope should be allowed: %v", err)
	}
	if err := capability.Allows(KindRead, Scope{
		WorkspaceID: "ws-2", PathPrefix: "src", SessionID: "sess-1", ConfigurationID: "cfg-1",
	}); err == nil {
		t.Fatal("another workspace should be rejected")
	}
	if err := capability.Allows(KindConfigure, Scope{
		WorkspaceID: "ws-1", PathPrefix: "src", SessionID: "sess-1", ConfigurationID: "cfg-1",
	}); err == nil {
		t.Fatal("not having the configure kind should be rejected")
	}
	if err := capability.Allows(Kind("root"), Scope{}); err == nil {
		t.Fatal("an unknown kind should be rejected")
	}
}

func TestDigestIsStableAndSemantic(t *testing.T) {
	first := mustGrant(t, testOptions())
	second := mustGrant(t, testOptions())
	digest := first.Digest()
	if len(digest) != 64 {
		t.Fatalf("digest length = %d, want 64", len(digest))
	}
	if _, err := hex.DecodeString(digest); err != nil {
		t.Fatalf("digest is not hexadecimal: %v", err)
	}
	if digest != second.Digest() {
		t.Fatal("capabilities with the same semantics should have the same digest")
	}

	reordered := testOptions()
	reordered.Kinds = []Kind{KindExecute, KindRead, KindWrite}
	reordered.Read = []string{"src/**"}
	if got := mustGrant(t, reordered).Digest(); got != digest {
		t.Fatal("kind order should not change the digest")
	}
	reorderedRights := testOptions()
	reorderedRights.Read = []string{"src/**"}
	reorderedRights.Write = []string{"src/**"}
	if got := mustGrant(t, reorderedRights).Digest(); got != digest {
		t.Fatal("path pattern order should not change the digest")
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
				t.Fatalf("changing %s should change the digest", tc.name)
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
					t.Fatalf("%s contains credential field %q", typ.Name(), typ.Field(i).Name)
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
		t.Fatalf("child session = %q, want sess-child", child.Scope().SessionID)
	}
	if child.Scope().WorkspaceID != parent.Scope().WorkspaceID ||
		child.Scope().PathPrefix != parent.Scope().PathPrefix ||
		child.Scope().ConfigurationID != parent.Scope().ConfigurationID {
		t.Fatalf("scope outside the session was modified: parent %+v, child %+v", parent.Scope(), child.Scope())
	}
	if parent.Scope().SessionID != "sess-1" {
		t.Fatalf("Narrow modified the parent capability: %q", parent.Scope().SessionID)
	}
	if child.Digest() == parent.Digest() {
		t.Fatal("rebinding the child session should change the digest")
	}
	if len(child.Kinds()) != len(parent.Kinds()) {
		t.Fatalf("kinds should stay unchanged when delegate removal is not requested: parent %v, child %v", parent.Kinds(), child.Kinds())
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
		t.Fatal("with delegate=false the child capability should not still be able to delegate")
	}
	if kindSet(child.Kinds())[KindDelegate] {
		t.Fatalf("with delegate=false the child capability still contains the delegate kind: %v", child.Kinds())
	}
	if err := child.Allows(KindDelegate, Scope{SessionID: "sess-child"}); err == nil {
		t.Fatal("after removing delegate, Allows should not permit delegation")
	}
	if !parent.Delegate() || !kindSet(parent.Kinds())[KindDelegate] {
		t.Fatal("Narrow modified the parent capability's delegate flag")
	}

	kept, err := parent.Narrow("sess-other", true)
	if err != nil {
		t.Fatalf("Narrow keeping delegate: %v", err)
	}
	if !kept.Delegate() || !kindSet(kept.Kinds())[KindDelegate] {
		t.Fatalf("with delegate=true the child capability should keep delegation: %v", kept.Kinds())
	}
	if err := kept.Allows(KindDelegate, Scope{
		WorkspaceID: "ws-1", PathPrefix: "src",
		SessionID: "sess-other", ConfigurationID: "cfg-1",
	}); err != nil {
		t.Fatalf("delegation should be allowed after keeping delegate: %v", err)
	}
}

func TestNarrowRejectsWidening(t *testing.T) {
	parent := mustGrant(t, testOptions())
	if _, err := parent.Narrow("sess-child", true); err == nil {
		t.Fatal("the child capability cannot add delegate when the parent lacks it")
	}
	if _, err := parent.Narrow("", false); err == nil {
		t.Fatal("an empty child session would degrade to a whole-session scope and should be rejected")
	}
	if _, err := parent.Narrow("sess\x00child", false); err == nil {
		t.Fatal("a session identifier containing control characters should be rejected")
	}

	unbound, err := Grant(Options{
		Options: auth.Options{Read: []string{"src/**"}, MaxBytes: 1024, MaxAtoms: 16},
		Kinds:   []Kind{KindRead},
	})
	if err != nil {
		t.Fatalf("create a parent capability without a session: %v", err)
	}
	if _, err := unbound.Narrow("", false); err == nil {
		t.Fatal("a parent capability without a session cannot be narrowed to a child without a session either")
	}
	bound, err := unbound.Narrow("sess-child", false)
	if err != nil {
		t.Fatalf("binding a child session to a parent capability without a session should be allowed: %v", err)
	}
	if bound.Scope().SessionID != "sess-child" {
		t.Fatalf("session after binding = %q", bound.Scope().SessionID)
	}
}

func TestNarrowKeepsPathAndAuthRights(t *testing.T) {
	parent := mustGrant(t, testOptions())
	child, err := parent.Narrow("sess-child", false)
	if err != nil {
		t.Fatalf("Narrow: %v", err)
	}
	if err := child.AllowsRead("src/pkg/main.go"); err != nil {
		t.Fatalf("the child capability should retain the parent's read permission: %v", err)
	}
	if err := child.AllowsRead("lib/main.go"); err == nil {
		t.Fatal("the child capability should not read outside the parent path scope")
	}
	if err := child.AllowsWrite("src/pkg/main.go"); err != nil {
		t.Fatalf("the child capability should retain the parent's write permission: %v", err)
	}
	if err := child.AllowsWrite("lib/main.go"); err == nil {
		t.Fatal("the child capability should not write outside the parent path scope")
	}
	if err := child.AllowsExec("go"); err != nil {
		t.Fatalf("the child capability should retain the parent's execute permission: %v", err)
	}
	if err := child.AllowsExec("sh"); err == nil {
		t.Fatal("the child capability should not gain executables the parent does not have")
	}
	for kind := range kindSet(child.Kinds()) {
		if !kindSet(parent.Kinds())[kind] {
			t.Fatalf("the child capability added a kind the parent does not have: %q", kind)
		}
	}
}

func TestGrantValidatesInput(t *testing.T) {
	if _, err := Grant(Options{Kinds: []Kind{Kind("root")}}); err == nil {
		t.Fatal("an unknown kind should be rejected")
	}
	opts := testOptions()
	opts.Scope.PathPrefix = "/src"
	if _, err := Grant(opts); err == nil {
		t.Fatal("an absolute path prefix should be rejected")
	}
	opts = testOptions()
	opts.Scope.PathPrefix = "src/../lib"
	if _, err := Grant(opts); err == nil {
		t.Fatal("a path prefix containing .. should be rejected")
	}
	opts = testOptions()
	opts.Scope.PathPrefix = "src/"
	if _, err := Grant(opts); err != nil {
		t.Fatalf("a trailing slash should be normalized: %v", err)
	}
}
