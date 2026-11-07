package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type coverageErrTool struct{}

func (coverageErrTool) Name() string       { return "read@err" }
func (coverageErrTool) Capability() string { return CapabilityRead }
func (coverageErrTool) Run([]byte) ([]byte, error) {
	return nil, errors.New("tool failure")
}

func coverageStore(t *testing.T) *Store {
	t.Helper()
	s, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func captureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	original := os.Stdout
	os.Stdout = writer
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&buf, reader)
		close(done)
	}()
	runErr := fn()
	_ = writer.Close()
	os.Stdout = original
	<-done
	_ = reader.Close()
	return buf.String(), runErr
}

func TestCoverageLoadUserSkipsCollisionsAndDuplicates(t *testing.T) {
	r := seedPreRegistry()
	dir := t.TempDir()
	path := filepath.Join(dir, "registry.json")
	if err := r.LoadUser(path); err != nil {
		t.Fatalf("missing file must be tolerated: %v", err)
	}
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := r.LoadUser(path); err != nil {
		t.Fatalf("empty file must be tolerated: %v", err)
	}

	before, err := r.Lookup("tool.fetch@v1")
	if err != nil {
		t.Fatal(err)
	}
	list := []Manifest{
		{ID: "tool.fetch@v1", Store: "user", Body: Body{Kind: "composite", Abstraction: "tampered"}},
		{ID: "app.one@v1", Store: "user", Body: Body{Kind: "atomic", Abstraction: "first"}},
		{ID: "app.one@v1", Store: "user", Body: Body{Kind: "atomic", Abstraction: "second"}},
		{ID: "app.two@v1", Store: "user", Body: Body{Kind: "atomic", Abstraction: "another"}},
	}
	data, err := json.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := r.LoadUser(path); err != nil {
		t.Fatalf("mixed file: %v", err)
	}
	after, err := r.Lookup("tool.fetch@v1")
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("pre entry must never be replaced by the user file: %v / %+v", err, after)
	}
	first, ok := r.GetUser("app.one@v1")
	if !ok || first.Body.Abstraction != "first" {
		t.Fatalf("duplicate id must keep the first entry, got %+v", first)
	}
	if got := r.Filter("", "", "user"); len(got) != 2 {
		t.Fatalf("user table must hold exactly 2 entries, got %d", len(got))
	}

	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := r.LoadUser(path); err == nil || !strings.Contains(err.Error(), "bad user file") {
		t.Fatalf("malformed user file must fail closed, got %v", err)
	}
	if err := r.LoadUser(dir); err == nil {
		t.Fatal("an unreadable registry path must surface its read error")
	}
}

func TestCoverageSaveUserRejectsPreCollision(t *testing.T) {
	r := seedPreRegistry()
	if err := r.update(func(s *registryState) error {
		m := s.pre["tool.fetch@v1"]
		m.Store = "user"
		s.user[m.ID] = m
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "registry.json")
	if err := r.SaveUser(path); err == nil || !strings.Contains(err.Error(), "collision") {
		t.Fatalf("a pre/user collision must not be persisted, got %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("no file may be written on collision, got %v", err)
	}
}

func TestCoverageRegistryConflictIsFailClosed(t *testing.T) {
	r := seedPreRegistry()
	if err := r.update(func(s *registryState) error {
		m := s.pre["tool.fetch@v1"]
		m.Store = "user"
		s.user[m.ID] = m
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Lookup("tool.fetch@v1"); err == nil || !strings.Contains(err.Error(), "both pre and user") {
		t.Fatalf("lookup must report the conflict, got %v", err)
	}
	if _, err := r.All(); err == nil || !strings.Contains(err.Error(), "collision on merge") {
		t.Fatalf("merge must report the collision, got %v", err)
	}
	if got := r.Filter("", "", ""); got != nil {
		t.Fatalf("filter must return no entries on a conflicted merge, got %+v", got)
	}
}

func TestCoverageEmissionDecisionBranches(t *testing.T) {
	t3 := func(channel, authRef, authConfirm string) Manifest {
		return Manifest{
			ID: "app.t3@v1", Store: "user",
			Body: Body{Kind: "event_template", Channel: channel, Effect: "api_call",
				Target: "model.call@v1", AuthRef: authRef, AuthConfirm: authConfirm},
		}
	}
	cases := []struct {
		name     string
		m        Manifest
		settings Settings
		breaking bool
		level    string
		permit   bool
	}{
		{"non-effect", Manifest{ID: "app.atomic@v1", Body: Body{Kind: "atomic"}}, Settings{}, false, "L2", true},
		{"external-no-credential", t3("external", "", "preauthorized"), Settings{}, false, "L0", false},
		{"external-blank-credential", t3("external", "   ", "preauthorized"), Settings{}, false, "L0", false},
		{"external-breaking", t3("external", "", "preauthorized"), Settings{}, true, "breaking", true},
		{"veto-overrides-preauthorized", t3("external", "did:key:z", "preauthorized"), Settings{ExternalVeto: []string{"app.t3@v1"}}, false, "L1", false},
		{"preauthorized", t3("external", "did:key:z", "preauthorized"), Settings{}, false, "L2", true},
		{"per-emission", t3("external", "did:key:z", "per_emission"), Settings{}, false, "L3", true},
		{"default-deny", t3("external", "did:key:z", ""), Settings{}, false, "L4", false},
		{"local-default-deny", t3("local", "", ""), Settings{}, false, "L4", false},
		{"local-per-emission", t3("local", "", "per_emission"), Settings{}, false, "L3", true},
		{"channel-alias-with-credential", t3(" eXtErNaL ", "did:key:z", "preauthorized"), Settings{}, false, "L2", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := decideEmission(tc.m, tc.settings, tc.breaking)
			if d.Level != tc.level || d.Permit != tc.permit {
				t.Fatalf("got level=%s permit=%v reason=%q", d.Level, d.Permit, d.Reason)
			}
			if d.Template != tc.m.ID || d.Channel != tc.m.Body.Channel || d.AuthRef != tc.m.Body.AuthRef || d.Reason == "" {
				t.Fatalf("decision must carry the manifest evidence, got %+v", d)
			}
		})
	}
}

func TestCoverageEffectiveCapsBranches(t *testing.T) {
	s := &registryState{
		pre:  map[string]Manifest{"p": {ID: "p", Caps: []string{"a", "b"}}},
		user: map[string]Manifest{"g": {ID: "g", InheritsFrom: "p"}},
	}
	cases := []struct {
		name string
		m    Manifest
		want []string
	}{
		{"explicit-caps-win", Manifest{Caps: []string{"z"}, InheritsFrom: "p"}, []string{"z"}},
		{"grandparent-chain", Manifest{InheritsFrom: "g"}, []string{"a", "b"}},
		{"missing-parent-composite", Manifest{InheritsFrom: "nope", Body: Body{Kind: "composite", Graph: []Node{{Ref: "r1"}, {Ref: "r2"}}}}, []string{"r1", "r2"}},
		{"missing-parent-atomic", Manifest{InheritsFrom: "nope", Body: Body{Kind: "atomic"}}, nil},
		{"composite-graph", Manifest{Body: Body{Kind: "composite", Graph: []Node{{Ref: "r3"}}}}, []string{"r3"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := effectiveCapsIn(s, tc.m); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("effectiveCapsIn=%v, want %v", got, tc.want)
			}
		})
	}
	r := &Registry{}
	r.st.Store(s)
	if err := r.ValidateInheritance(Manifest{InheritsFrom: "p", Caps: []string{"a"}, Body: Body{Kind: "event_template"}}); err != nil {
		t.Fatalf("an empty T3 target needs no scope entry: %v", err)
	}
	if err := r.ValidateInheritance(Manifest{InheritsFrom: "p", Caps: []string{"a"}, Body: Body{Kind: "composite"}}); err != nil {
		t.Fatalf("an empty T1 graph needs no scope entry: %v", err)
	}
}

func TestCoverageTierAndTemplateBoundaries(t *testing.T) {
	if Tier(99).String() != "?" {
		t.Fatal("unknown tier must not stringify as a real tier")
	}
	if got := (Manifest{Body: Body{Kind: "unspecified"}}).Tier(); got != TierT0 {
		t.Fatalf("unknown kind defaults to T0, got %s", got)
	}
	r := seedRegistry()
	if _, _, err := r.RunComposite("dsh.atomic.read@v1", stubGate{}); err == nil {
		t.Fatal("a non-T1 manifest must not run as a composite")
	}
	if _, _, err := r.EmitTemplate("missing@v1", Settings{}, false); err == nil {
		t.Fatal("an unknown template must be rejected")
	}
	if _, _, err := r.EmitTemplate("dsh.atomic.read@v1", Settings{}, false); err == nil {
		t.Fatal("a non-T3 manifest must be rejected as a template")
	}
	e, d, err := r.EmitTemplate("dsh.effect.git_push@v1", Settings{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if e.Template != "dsh.effect.git_push@v1" || e.Scope != "task" || d.Level != "L4" || d.Permit {
		t.Fatalf("a template without authorization must be denied, got %+v / %+v", e, d)
	}
}

func TestCoverageParseHelpers(t *testing.T) {
	params := parseParams("alpha=one\n beta = two = three \nlonely\n=leading\n\n   \n")
	want := map[string]any{
		"alpha": "one", "beta": "two = three", "lonely": "", "=leading": "",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("parseParams=%v, want %v", params, want)
	}
	if got := parseParams(""); len(got) != 0 {
		t.Fatalf("empty params must be a usable empty map, got %v", got)
	}
	if got := parseCaps("a,b\nc d , ,e"); !reflect.DeepEqual(got, []string{"a", "b", "c", "d", "e"}) {
		t.Fatalf("parseCaps=%v", got)
	}
	if got := parseCaps("  , \n "); got != nil {
		t.Fatalf("blank caps must be nil, got %v", got)
	}
}

func TestCoverageWorldDirectory(t *testing.T) {
	root := t.TempDir()
	s := coverageStore(t)
	dir := filepath.Join(root, "world")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 9; i++ {
		name := fmt.Sprintf("f%02d.md", i)
		if err := os.WriteFile(filepath.Join(dir, name), []byte("body "+name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, ".hidden"), []byte("hidden"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "subdir"), 0o755); err != nil {
		t.Fatal(err)
	}
	w, err := OpenWorld(s, dir)
	if err != nil {
		t.Fatal(err)
	}
	read, err := w.Read()
	if err != nil {
		t.Fatal(err)
	}
	keys := sortedKeys(read)
	if len(keys) != maxWorldKeys || keys[0] != "f00.md" || keys[len(keys)-1] != "f07.md" {
		t.Fatalf("Read must be sorted and capped at %d, got %v", maxWorldKeys, keys)
	}
	body, err := s.Get(read["f00.md"])
	if err != nil || string(body) != "body f00.md" {
		t.Fatalf("Read must hash the file bytes, got %q / %v", body, err)
	}

	// The mounted directory is an import source, not the world (I-R5): until a
	// frame is committed, the committed world stays empty.
	if committed, err := w.Current(); err != nil || len(committed) != 0 {
		t.Fatalf("the committed world must stay empty until an import is committed, got %v / %v", committed, err)
	}
	if _, err := w.Acquire(); err == nil {
		t.Fatal("Acquire over an empty committed world must error, even with files on disk")
	}
}

func TestCommittedWorldIgnoresDisk(t *testing.T) {
	root := t.TempDir()
	worldDir := filepath.Join(root, "world")
	if err := os.MkdirAll(worldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worldDir, "note.md"), []byte("first\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	server, err := OpenServer(filepath.Join(root, "state"), worldDir, func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	before, err := server.World.Current()
	if err != nil {
		t.Fatal(err)
	}
	if len(before) != 1 {
		t.Fatalf("the import must have committed one file, got %v", before)
	}

	if err := os.WriteFile(filepath.Join(worldDir, "note.md"), []byte("second\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worldDir, "new.md"), []byte("third\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	after, err := server.World.Current()
	if err != nil {
		t.Fatal(err)
	}
	if !sameFiles(before, after) {
		t.Fatalf("an external edit must not reach the committed world: %v -> %v", before, after)
	}
	input, err := server.World.Acquire()
	if err != nil {
		t.Fatal(err)
	}
	if len(input.Obs) != 1 || input.Obs[0].Key != "note.md" {
		t.Fatalf("explore must pin the committed world, not the disk, got %+v", input.Obs)
	}
}

func TestCoverageWorldMemoryAndOpenErrors(t *testing.T) {
	s := coverageStore(t)
	w, err := OpenWorld(s, "")
	if err != nil {
		t.Fatal(err)
	}
	if keys, err := w.Keys(); err != nil || len(keys) != 0 {
		t.Fatalf("fresh in-memory world must be empty, got %v / %v", keys, err)
	}
	if _, err := w.Acquire(); err == nil {
		t.Fatal("Acquire on an empty world must fail rather than invent inputs")
	}
	blob, err := s.Put([]byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	w.setFiles(map[string]string{"b.md": blob, "a.md": blob})
	current, err := w.Current()
	if err != nil || len(current) != 2 {
		t.Fatalf("Current must project the in-memory files, got %v / %v", current, err)
	}
	input, err := w.Acquire()
	if err != nil || len(input.Obs) != 2 || input.Obs[0].Key != "a.md" {
		t.Fatalf("Acquire must sort in-memory keys, got %+v / %v", input, err)
	}
	root := t.TempDir()
	if _, err := OpenWorld(s, filepath.Join(root, "missing")); err == nil {
		t.Fatal("a missing world directory must be reported")
	}
	file := filepath.Join(root, "not-a-dir")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenWorld(s, file); err == nil {
		t.Fatal("a file is not a world directory")
	}
}

func TestCoverageReadTextFileBranches(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.md")
	if err := os.WriteFile(path, []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	if body, ok, err := readTextFile(path); err != nil || !ok || string(body) != "text" {
		t.Fatalf("plain text must be readable, got %q / %v / %v", body, ok, err)
	}
	big := filepath.Join(dir, "big.md")
	if err := os.WriteFile(big, []byte(strings.Repeat("x", maxWorldFile+1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := readTextFile(big); err != nil || ok {
		t.Fatalf("oversized files must be skipped, got %v / %v", ok, err)
	}
	binary := filepath.Join(dir, "binary.md")
	if err := os.WriteFile(binary, []byte{'a', 0, 'b'}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := readTextFile(binary); err != nil || ok {
		t.Fatalf("NUL bytes must be skipped, got %v / %v", ok, err)
	}
	if _, _, err := readTextFile(filepath.Join(dir, "missing.md")); err == nil {
		t.Fatal("a stat failure must be surfaced")
	}
	if _, ok, err := readTextFile(dir); err != nil || ok {
		t.Fatalf("a non-regular file must be skipped, not abort the whole world read: ok=%v err=%v", ok, err)
	}
}

func TestCoverageKernelHelpers(t *testing.T) {
	if got := normalizePath("a\\b"); got != "a/b" {
		t.Fatalf("normalizePath=%q", got)
	}
	if got := normalizePath("./x"); got != "x" {
		t.Fatalf("normalizePath=%q", got)
	}
	if got := (Denied{Denial: DenialNoGrant, Detail: "detail"}).Error(); got != "no_grant: detail" {
		t.Fatalf("Denied.Error=%q", got)
	}
	var denied Denied
	if _, err := NewAuthorizer(nil).Permit(toolNamed("read@v1"), 0, 1); !errors.As(err, &denied) || denied.Denial != DenialNoGrant {
		t.Fatalf("empty authorizer must name no_grant, got %v", err)
	}
	if capabilityOf("not-a-variant") != "" {
		t.Fatal("an unknown tool has no capability")
	}
	s := coverageStore(t)
	if got := preview(s, ""); got != "" {
		t.Fatalf("an empty blob id has no preview, got %q", got)
	}
	short, _ := s.Put([]byte("short"))
	if got := preview(s, short); got != "short" {
		t.Fatalf("preview=%q", got)
	}
	long := strings.Repeat("x", 300)
	longID, _ := s.Put([]byte(long))
	if got := preview(s, longID); !strings.HasPrefix(got, strings.Repeat("x", 240)) || !strings.HasSuffix(got, "…") {
		t.Fatalf("long preview must be truncated, got %d bytes", len(got))
	}
	if got := preview(s, strings.Repeat("0", 64)); !strings.HasPrefix(got, "<") || !strings.Contains(got, "no_such_blob") {
		t.Fatalf("an unreadable blob must show its error, got %q", got)
	}
}

func TestCoverageVariantOutputs(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"read@v1", " a ", "v1: a "},
		{"read@v2", "ab", "v2:AB"},
		{"read@v3", "  hi \n", "v3:hi"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v, err := LookupVariant(tc.name)
			if err != nil {
				t.Fatal(err)
			}
			out, err := v.Build().Run([]byte(tc.in))
			if err != nil || string(out) != tc.want {
				t.Fatalf("%s produced %q / %v, want %q", tc.name, out, err, tc.want)
			}
		})
	}
}

func TestCoverageReportSummary(t *testing.T) {
	report := Report{Reproducibility: ReproducibilityDiverged}
	if got := report.Summary(); got != "replay diverged — no attribution" {
		t.Fatalf("diverged summary=%q", got)
	}
	report.Reproducibility = ReproducibilityVerified
	report.Conclusion = &Conclusion{Claim: ClaimAttribution}
	report.Arms = []ArmResult{{Obs: []Observation{{}, {}, {}}}}
	report.Diff = []DiffRow{{}, {}}
	if got := report.Summary(); got != "2 of 3 input(s) differ" {
		t.Fatalf("attributed summary=%q", got)
	}
	report.Conclusion = nil
	if got := report.Summary(); got != "no difference — the swap changed nothing observable" {
		t.Fatalf("empty summary=%q", got)
	}
	if got := joinKeys([]string{"a", "b"}); got != "a, b" {
		t.Fatalf("joinKeys=%q", got)
	}
	if got := joinKeys(nil); got != "" {
		t.Fatalf("joinKeys(nil)=%q", got)
	}
}

func TestCoverageReproduceDivergenceBranches(t *testing.T) {
	s := coverageStore(t)
	in, _ := s.Put([]byte("hello"))
	outBytes, _ := toolNamed("read@v1").Run([]byte("hello"))
	out, _ := s.Put(outBytes)
	other, _ := s.Put([]byte("other"))
	missing := strings.Repeat("0", 64)
	cases := []struct {
		name     string
		obs      Observation
		world    map[string]string
		baseline Tool
		want     string
	}{
		{"no-input-blob", Observation{Key: "a.md", Out: out}, nil, toolNamed("read@v1"), DivergenceMissingInput},
		{"unreadable-input", Observation{Key: "a.md", In: missing, Out: out}, nil, toolNamed("read@v1"), DivergenceMissingInput},
		{"no-output-blob", Observation{Key: "a.md", In: in}, nil, toolNamed("read@v1"), DivergenceMissingOutput},
		{"unreadable-output", Observation{Key: "a.md", In: in, Out: "ZZ"}, nil, toolNamed("read@v1"), DivergenceMissingOutput},
		{"key-gone", Observation{Key: "a.md", In: in, Out: out}, map[string]string{}, toolNamed("read@v1"), DivergenceWorldDrift},
		{"bytes-changed", Observation{Key: "a.md", In: in, Out: out}, map[string]string{"a.md": other}, toolNamed("read@v1"), DivergenceWorldDrift},
		{"output-mismatch", Observation{Key: "a.md", In: in, Out: other}, nil, toolNamed("read@v1"), DivergenceOutputMismatch},
		{"tool-fails", Observation{Key: "a.md", In: in, Out: out}, nil, coverageErrTool{}, DivergenceOutputMismatch},
		{"clean", Observation{Key: "a.md", In: in, Out: out}, nil, toolNamed("read@v1"), ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := Backtest{Store: s, Baseline: tc.baseline,
				Inputs: InputSet{Obs: []Observation{tc.obs}}, CurrentWorld: tc.world}
			got := b.reproduce()
			if tc.want == "" {
				if len(got) != 0 {
					t.Fatalf("clean replay must not diverge, got %+v", got)
				}
				return
			}
			if len(got) != 1 || got[0].Kind != tc.want {
				t.Fatalf("want %s, got %+v", tc.want, got)
			}
		})
	}
}

func TestCoverageBacktestErrorPaths(t *testing.T) {
	s := coverageStore(t)
	missing := strings.Repeat("0", 64)
	base := Backtest{
		Checkpoint: "cp", Mode: ModeExplore,
		Inputs:   InputSet{Origin: OriginAcquire, Obs: []Observation{{Key: "a.md", In: missing}}},
		Baseline: toolNamed("read@v1"), Variant: toolNamed("read@v2"), Store: s,
	}
	if _, err := base.Run(); err == nil || !strings.Contains(err.Error(), "baseline a.md") {
		t.Fatalf("an unreadable input must fail the baseline arm, got %v", err)
	}
	valid, _ := s.Put([]byte("x"))
	base.Inputs.Obs = []Observation{{Key: "a.md", In: valid}}
	base.Variant = coverageErrTool{}
	if _, err := base.Run(); err == nil || !strings.Contains(err.Error(), "variant a.md") {
		t.Fatalf("a failing variant tool must fail its arm, got %v", err)
	}
	if _, err := (Backtest{Store: s}).diff([]Observation{{Key: "a"}}, nil); !errors.Is(err, ErrMixedInput) {
		t.Fatalf("arms with different lengths must fail, got %v", err)
	}
	if _, err := (Backtest{Store: s}).diff([]Observation{{Key: "a"}}, []Observation{{Key: "b"}}); !errors.Is(err, ErrMixedInput) {
		t.Fatalf("arms with different key order must fail, got %v", err)
	}
	rows, err := (Backtest{Store: s}).diff([]Observation{{Key: "a", Out: "x"}}, []Observation{{Key: "a", Out: "x"}})
	if err != nil || len(rows) != 0 {
		t.Fatalf("identical outputs produce no diff rows, got %v / %v", rows, err)
	}
}

func TestCoverageStoreErrors(t *testing.T) {
	cases := []struct {
		name    string
		prepare func(string) error
		wantErr error
	}{
		{"bad-format-json", func(root string) error {
			return os.WriteFile(filepath.Join(root, FormatFile), []byte("{"), 0o644)
		}, ErrFormat},
		{"wrong-format-version", func(root string) error {
			return os.WriteFile(filepath.Join(root, FormatFile), []byte(`{"format_version":1}`), 0o644)
		}, ErrFormat},
		{"unreadable-format", func(root string) error {
			return os.Mkdir(filepath.Join(root, FormatFile), 0o755)
		}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if err := tc.prepare(root); err != nil {
				t.Fatal(err)
			}
			_, err := OpenStore(root)
			if err == nil {
				t.Fatal("OpenStore must reject a broken state root")
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("want %v, got %v", tc.wantErr, err)
			}
		})
	}
	s := &Store{root: filepath.Join("state", "root")}
	if got := s.ObjectPath(""); got != filepath.Join("state", "root", "objects") {
		t.Fatalf("ObjectPath(%q)=%q", "", got)
	}
	if got := s.ObjectPath("a"); got != filepath.Join("state", "root", "objects", "a") {
		t.Fatalf("ObjectPath(%q)=%q", "a", got)
	}
	if got := s.ObjectPath("ab"); got != filepath.Join("state", "root", "objects", "ab", "ab") {
		t.Fatalf("ObjectPath(%q)=%q", "ab", got)
	}
	root := t.TempDir()
	blocker := filepath.Join(root, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := (&Store{root: blocker}).Put([]byte("y")); err == nil {
		t.Fatal("Put must surface an unwritable object root")
	}
}

func TestCoverageJournalRecordErrors(t *testing.T) {
	j := &Journal{}
	for _, raw := range []string{
		"not-json",
		`{"v":1,"kind":"grant"}`,
		`{"v":2,"kind":"unknown"}`,
	} {
		if err := j.index([]byte(raw)); !errors.Is(err, ErrBadRecord) {
			t.Fatalf("index(%q) must name a bad record, got %v", raw, err)
		}
	}
	path := filepath.Join(t.TempDir(), JournalFile)
	if err := os.WriteFile(path, []byte("not-json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenJournal(path); err == nil || !strings.Contains(err.Error(), JournalFile+":1") {
		t.Fatalf("a bad journal line must be located, got %v", err)
	}
	if err := os.WriteFile(path, []byte("\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writer, err := OpenJournal(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.Append(Grant{V: FormatVersion, Kind: KindGrant, GrantID: "g"}); err != nil {
		t.Fatal(err)
	}
	loaded, err := OpenJournal(path)
	if err != nil || len(loaded.Grants()) != 1 {
		t.Fatalf("blank lines must be skipped, got %v / %v", err, loaded)
	}
	if _, err := OpenJournal(filepath.Join(t.TempDir(), "missing.jsonl")); err != nil {
		t.Fatalf("a missing journal is an empty journal, got %v", err)
	}
	broken := &Journal{path: filepath.Join(t.TempDir(), "missing", JournalFile)}
	if err := broken.Append(Grant{V: FormatVersion, Kind: KindGrant}); err == nil {
		t.Fatal("an unwritable journal path must fail the append")
	}
	if err := broken.Append(make(chan int)); err == nil {
		t.Fatal("an unmarshalable record must fail before any write")
	}
}

func TestCoverageAtomicWriteErrors(t *testing.T) {
	dir := t.TempDir()
	if err := writeFileAtomic(filepath.Join(dir, "missing", "x"), []byte("x")); err == nil {
		t.Fatal("a missing target directory must fail the atomic write")
	}
	path := filepath.Join(dir, "x")
	if err := writeFileAtomic(path, []byte("first")); err != nil {
		t.Fatal(err)
	}
	if err := writeFileAtomic(path, []byte("second")); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || string(raw) != "second" {
		t.Fatalf("an atomic overwrite must replace the content, got %q / %v", raw, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".partial-") {
			t.Fatalf("temporary file %s was left behind", entry.Name())
		}
	}
	if err := writeJSONAtomic(path, make(chan int)); err == nil {
		t.Fatal("an unmarshalable value must fail before any write")
	}
	if err := writeFileAtomic(dir, []byte("x")); err == nil {
		t.Fatal("renaming onto a directory must surface the failure")
	}
}

func TestCoverageLoadSettingsErrors(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "settings.json")
	if s, err := loadSettings(root); err != nil || len(s.CorePaths) != 0 || len(s.ExternalVeto) != 0 {
		t.Fatalf("a missing settings file means empty settings, got %+v / %v", s, err)
	}
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if s, err := loadSettings(root); err != nil || len(s.CorePaths) != 0 {
		t.Fatalf("an empty settings file means empty settings, got %+v / %v", s, err)
	}
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadSettings(root); err == nil || !strings.Contains(err.Error(), "bad file") {
		t.Fatalf("malformed settings must fail closed, got %v", err)
	}
	if err := os.WriteFile(path, []byte(`{"external_veto":["app.x@v1"],"core_paths":["go"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := loadSettings(root)
	if err != nil || !reflect.DeepEqual(s.ExternalVeto, []string{"app.x@v1"}) || !reflect.DeepEqual(s.CorePaths, []string{"go"}) {
		t.Fatalf("snake_case settings keys must load, got %+v / %v", s, err)
	}
}

func TestCoverageOpenServerFailures(t *testing.T) {
	now := func() int64 { return 1000 }
	root := t.TempDir()
	if _, err := OpenServer(root, filepath.Join(root, "missing-world"), now); err == nil {
		t.Fatal("a missing world directory must fail server startup")
	}
	badRegistry := t.TempDir()
	if err := os.WriteFile(filepath.Join(badRegistry, "registry.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenServer(badRegistry, "", now); err == nil {
		t.Fatal("a malformed user registry must fail server startup")
	}
	badSettings := t.TempDir()
	if err := os.WriteFile(filepath.Join(badSettings, "settings.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenServer(badSettings, "", now); err == nil {
		t.Fatal("malformed settings must fail server startup")
	}
}

func TestCoverageRunBacktestFailures(t *testing.T) {
	server, err := OpenServer(t.TempDir(), "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	cases := []struct {
		name    string
		request backtestRequest
		want    error
	}{
		{"unknown-mode", backtestRequest{Variant: "read@v2", Mode: "nope"}, ErrUnsupported},
		{"unknown-variant", backtestRequest{Variant: "nope", Mode: "replay"}, ErrUnknownVar},
		{"unknown-checkpoint", backtestRequest{Variant: "read@v2", Mode: "replay", Checkpoint: "nope"}, ErrMissingPin},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := server.runBacktest(tc.request); !errors.Is(err, tc.want) {
				t.Fatalf("want %v, got %v", tc.want, err)
			}
		})
	}
	if _, err := server.dispatch("checkpoint", "a.md", ""); err != nil {
		t.Fatal(err)
	}
	snapshot, _ := server.Journal.LatestSnapshot()
	if _, err := server.runBacktest(backtestRequest{Variant: "read@v2", Mode: "replay", Checkpoint: snapshot.ID}); !errors.Is(err, ErrMissingPin) {
		t.Fatalf("a checkpoint with no factual run must refuse to pin, got %v", err)
	}
}

func TestCoverageReadOnlyStateReport(t *testing.T) {
	root := t.TempDir()
	server, err := OpenServer(root, "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	server.Close()
	out, err := captureStdout(t, func() error { return readState(root) })
	if err != nil {
		t.Fatalf("readState on a seeded root: %v", err)
	}
	for _, want := range []string{FormatFile, JournalFile, "anchors", "delta frames", "objects"} {
		if !strings.Contains(out, want) {
			t.Fatalf("readState output must contain %q, got %q", want, out)
		}
	}
	if err := os.Remove(filepath.Join(root, FormatFile)); err != nil {
		t.Fatal(err)
	}
	if _, err := captureStdout(t, func() error { return readState(root) }); err == nil {
		t.Fatal("a missing format file must be reported")
	}
	if err := os.WriteFile(filepath.Join(root, FormatFile), []byte(`{"format_version":2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, JournalFile), []byte("not-json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := captureStdout(t, func() error { return readState(root) }); err == nil {
		t.Fatal("a malformed journal line must be reported")
	}
	if err := os.WriteFile(filepath.Join(root, JournalFile), []byte(`{"v":2,"kind":"snapshot","files":"oops"}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := captureStdout(t, func() error { return readState(root) }); err == nil {
		t.Fatal("a malformed snapshot frame must be reported")
	}
}

func TestCoverageSmokeClosedLoop(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMP", tmp)
	t.Setenv("TEMP", tmp)
	t.Setenv("TMPDIR", tmp)
	out, err := captureStdout(t, func() error { return runSmoke(func() int64 { return 1000 }) })
	if err != nil {
		t.Fatalf("smoke closed loop: %v\n%s", err, out)
	}
	if !strings.Contains(out, "all checks passed") ||
		!strings.Contains(out, "external edit after import: invisible") {
		t.Fatalf("smoke must exercise both the seeded world and the read-only mount, got %q", out)
	}
}

func TestCoverageEvidenceRows(t *testing.T) {
	j := &Journal{
		snapshots: []SnapshotRecord{{ID: "s0", At: 100}, {ID: "s1", At: 100}},
		runs: []RunRecord{
			{RunID: "r1", Checkpoint: "s0", At: 100, Arm: ArmBaseline, Tool: "read@v1", InputOrigin: OriginPin, Samples: []Observation{{Key: "a.md"}}},
			{RunID: "r2", Checkpoint: "other", At: 100, Arm: ArmVariant, Tool: "read@v2"},
		},
		conclusions: []ConclusionRecord{
			{RunID: "r1", At: 150, Conclusion: Conclusion{Claim: ClaimAttribution, Diff: []DiffRow{{}}}},
			{RunID: "r2", At: 250, Conclusion: Conclusion{Claim: ClaimAttribution}},
		},
	}
	s := &Server{Journal: j}
	rows := s.conclusionEvidence(j.snapshots[0])
	if len(rows) != 1 || rows[0].row.Kind != "conclusion" || rows[0].row.Detail != "1 diff rows" {
		t.Fatalf("a conclusion belongs to the checkpoint of its own run, got %+v", rows)
	}
	if rows := s.conclusionEvidence(j.snapshots[1]); len(rows) != 0 {
		t.Fatalf("no run is pinned to s1, so no conclusion belongs to it, got %+v", rows)
	}
	if got := s.runEvidence(j.snapshots[0]); len(got) != 1 || got[0].row.Kind != "execution" {
		t.Fatalf("run evidence must be scoped to the frame id, got %+v", got)
	}
	if got := s.runEvidence(j.snapshots[1]); len(got) != 0 {
		t.Fatalf("the same wall-clock second must not leak runs into another frame, got %+v", got)
	}
	if got := s.baselineCheckpoint(); got != "s0" {
		t.Fatalf("baselineCheckpoint=%q", got)
	}
	if got := (&Server{Journal: &Journal{}}).baselineCheckpoint(); got != "" {
		t.Fatalf("an empty journal has no baseline checkpoint, got %q", got)
	}
	for i := 0; i < 12; i++ {
		j.conclusions = append(j.conclusions, ConclusionRecord{RunID: "r1", At: 150, Conclusion: Conclusion{Claim: ClaimAttribution}})
	}
	if got := s.stepEvidence(j.snapshots[0]); len(got) != 8 {
		t.Fatalf("step evidence must be capped at 8 rows, got %d", len(got))
	}
}

func TestCoverageSeekRangeErrors(t *testing.T) {
	j := &Journal{snapshots: []SnapshotRecord{{ID: "d", Forward: []Change{{Path: "a.md"}}}}}
	for _, target := range []int{-1, 1} {
		if _, _, err := j.Seek(target); err == nil {
			t.Fatalf("frame %d must be out of range", target)
		}
	}
	if _, _, err := j.seekLocked(0); err == nil || !strings.Contains(err.Error(), "no checkpoint") {
		t.Fatalf("a chain with no anchor must refuse to seek, got %v", err)
	}
	if got := j.FrameFiles(-1); len(got) != 0 {
		t.Fatalf("an out-of-range frame has no files, got %v", got)
	}
}

func TestCoverageProtectedPathAndSameFiles(t *testing.T) {
	cases := []struct {
		path  string
		paths []string
		want  bool
	}{
		{"go", nil, false},
		{"go", []string{""}, false},
		{"go", []string{"go"}, true},
		{"go/store.go", []string{"go"}, true},
		{"go/store.go", []string{"go/"}, true},
		{"gopher.md", []string{"go/"}, false},
	}
	for _, tc := range cases {
		if got := protectedPath(tc.path, tc.paths); got != tc.want {
			t.Fatalf("protectedPath(%q, %v)=%v, want %v", tc.path, tc.paths, got, tc.want)
		}
	}
	if !sameFiles(nil, nil) || !sameFiles(map[string]string{"a": "1"}, map[string]string{"a": "1"}) {
		t.Fatal("equal file tables must compare equal")
	}
	if sameFiles(map[string]string{"a": "1"}, map[string]string{"a": "2"}) {
		t.Fatal("different blob ids must not compare equal")
	}
	if sameFiles(map[string]string{"a": "1"}, map[string]string{"a": "1", "b": "2"}) {
		t.Fatal("different key counts must not compare equal")
	}
}

func TestCoverageSeedDemoFailures(t *testing.T) {
	s := coverageStore(t)
	broken := &Journal{path: t.TempDir()}
	if _, err := SeedDemo(s, broken, 1000); err == nil {
		t.Fatal("SeedDemo must surface a failed journal append")
	}
	if err := SeedDemoGrants(broken, 999, 1000); err == nil {
		t.Fatal("SeedDemoGrants must surface a failed journal append")
	}
}

func TestCoverageEmitErrorPaths(t *testing.T) {
	r := seedRegistry()
	if _, _, _, err := r.Emit("missing@v1", stubGate{}, Settings{}, false); err == nil {
		t.Fatal("an unknown composite must not be emitted")
	}
	if err := r.RegisterUser(Manifest{
		ID: "app.bad@v1", Store: "user",
		Body: Body{Kind: "composite", Graph: []Node{{Ref: "missing@v1", Out: "x"}}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := r.Emit("app.bad@v1", stubGate{}, Settings{}, false); err == nil {
		t.Fatal("a composite with an unknown ref must not be emitted")
	}
}

func TestCoverageEditActorFailures(t *testing.T) {
	s := coverageStore(t)
	empty := &Server{Store: s, Journal: &Journal{}, World: &World{Store: s, Files: map[string]string{}}}
	if _, err := empty.appendEditFrame("a.md", "x", ""); err == nil || !strings.Contains(err.Error(), "no checkpoint") {
		t.Fatalf("editing without a checkpoint must fail, got %v", err)
	}
	if err := empty.applyCheckpoint("a.md"); err == nil {
		t.Fatal("applyCheckpoint without a checkpoint must fail")
	}
}

func TestCoverageRunBacktestAcquireFailure(t *testing.T) {
	root := t.TempDir()
	worldDir := filepath.Join(root, "world")
	if err := os.MkdirAll(worldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worldDir, "big.md"), []byte(strings.Repeat("x", maxWorldFile+1)), 0o644); err != nil {
		t.Fatal(err)
	}
	// The oversized file is skipped by the import, so nothing is committed.
	// OpenServer must not create the seed demo world when a mount is given:
	// that would inject files nobody imported.
	server, err := OpenServer(filepath.Join(root, "state"), worldDir, func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	if snapshots := server.Journal.Snapshots(); len(snapshots) != 0 {
		t.Fatalf("a mount with no readable file must commit nothing, got %d frame(s)", len(snapshots))
	}
	if _, err := server.runBacktest(backtestRequest{Variant: "read@v2", Mode: "explore"}); err == nil {
		t.Fatal("explore must fail when the world has no readable text file")
	}
}
