package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	attackHelperEnv = "REASSAY_ATTACK_HELPER"
	attackRootEnv   = "REASSAY_ATTACK_ROOT"
)

func attackWriteRegistry(t *testing.T, path string, list []Manifest) {
	t.Helper()
	raw, err := json.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func attackDeepChain(n int) []Manifest {
	out := make([]Manifest, 0, n)
	for i := 0; i < n; i++ {
		m := Manifest{ID: fmt.Sprintf("chain.%04d", i), Store: "user", Body: Body{Kind: "atomic"}}
		if i+1 < n {
			m.InheritsFrom = fmt.Sprintf("chain.%04d", i+1)
		}
		out = append(out, m)
	}
	return out
}

func attackCycleHelper() {
	mode := os.Getenv(attackHelperEnv)
	start := "cycle.a"
	switch mode {
	case "self-reference":
		start = "self.a"
	case "deep-chain":
		start = "chain.0000"
	}
	r := seedPreRegistry()
	if err := r.LoadUser(filepath.Join(os.Getenv(attackRootEnv), "registry.json")); err != nil {
		fmt.Println("cycle-load-error:", err)
		return
	}
	m := Manifest{ID: "attack.new@v1", Store: "user", InheritsFrom: start, Body: Body{Kind: "atomic"}}
	if err := r.ValidateInheritance(m); err != nil {
		fmt.Println("cycle-rejected:", err)
		return
	}
	fmt.Println("cycle-accepted")
}

func TestAttackInheritanceCyclesAreFailClosed(t *testing.T) {
	if os.Getenv(attackHelperEnv) != "" {
		attackCycleHelper()
		return
	}
	cases := []struct {
		name string
		list []Manifest
	}{
		{"two-node-cycle", []Manifest{
			{ID: "cycle.a", Store: "user", InheritsFrom: "cycle.b", Body: Body{Kind: "atomic"}},
			{ID: "cycle.b", Store: "user", InheritsFrom: "cycle.a", Body: Body{Kind: "atomic"}},
		}},
		{"self-reference", []Manifest{
			{ID: "self.a", Store: "user", InheritsFrom: "self.a", Body: Body{Kind: "atomic"}},
		}},
		{"deep-chain", attackDeepChain(128)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			attackWriteRegistry(t, filepath.Join(dir, "registry.json"), tc.list)
			cmd := exec.Command(os.Args[0], "-test.run=^TestAttackInheritanceCyclesAreFailClosed$")
			cmd.Env = append(os.Environ(), attackHelperEnv+"="+tc.name, attackRootEnv+"="+dir)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("a hostile inheritance chain crashed the process: %v\n%s", err, out)
			}
			if !bytes.Contains(out, []byte("cycle-rejected")) {
				t.Fatalf("a hostile inheritance chain must be rejected fail-closed, got %q", out)
			}
		})
	}
}

func TestAttackInheritanceChainGuards(t *testing.T) {
	r := seedPreRegistry()
	if err := r.ValidateInheritance(Manifest{ID: "plain@v1", Body: Body{Kind: "atomic"}}); err != nil {
		t.Fatalf("a manifest with no inheritance must pass: %v", err)
	}
	if err := r.ValidateInheritance(Manifest{ID: "ghost@v1", InheritsFrom: "absent@v1", Body: Body{Kind: "atomic"}}); err == nil {
		t.Fatal("an unknown parent must be rejected")
	}
	list := attackDeepChain(maxInheritanceDepth + 2)
	for _, m := range list {
		if err := r.RegisterUser(m); err != nil {
			t.Fatalf("seed chain node %s: %v", m.ID, err)
		}
	}
	within := Manifest{ID: "within@v1", InheritsFrom: "chain.0000", Body: Body{Kind: "atomic"}}
	if err := r.ValidateInheritance(within); err == nil {
		t.Fatal("a chain reaching the depth ceiling must be rejected")
	}
	short := attackDeepChain(4)
	r2 := seedPreRegistry()
	for _, m := range short {
		if err := r2.RegisterUser(m); err != nil {
			t.Fatal(err)
		}
	}
	if err := r2.ValidateInheritance(Manifest{ID: "ok@v1", InheritsFrom: "chain.0000", Body: Body{Kind: "atomic"}}); err != nil {
		t.Fatalf("a short legal chain must still pass: %v", err)
	}
}

func TestAttackStoreHasRejectsNonBlobIDs(t *testing.T) {
	s, err := OpenStore(filepath.Join(t.TempDir(), "state"))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"ab", "../../secret", "..\\..\\secret", strings.Repeat("A", 64), strings.Repeat("0", 65)} {
		t.Run(id, func(t *testing.T) {
			p := s.ObjectPath(id)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Skipf("cannot stage the escape target: %v", err)
			}
			if err := os.WriteFile(p, []byte("planted"), 0o644); err != nil {
				t.Skipf("cannot plant the escape target: %v", err)
			}
			if s.Has(id) {
				t.Fatalf("Has(%q) must reject a non-blob id before touching the filesystem", id)
			}
		})
	}
}

func TestAttackWorldRejectsNonRegularFiles(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(t.TempDir(), "state"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := readTextFile(dir); err != nil || ok {
		t.Fatalf("a directory must be refused without an error, got ok=%v err=%v", ok, err)
	}
	secret := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(secret, []byte("top-secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.md")
	if err := os.Symlink(secret, link); err != nil {
		t.Skipf("symlinks unavailable in this environment: %v", err)
	}
	w, err := OpenWorld(store, dir)
	if err != nil {
		t.Fatal(err)
	}
	keys, err := w.Keys()
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range keys {
		if key == "link.md" {
			t.Fatal("a symlink must not be listed as a world input")
		}
	}
	current, err := w.Current()
	if err != nil {
		t.Fatal(err)
	}
	if _, leaked := current["link.md"]; leaked {
		t.Fatal("a symlink pointing outside the world dir leaked into Current()")
	}
}

func TestAttackCloseIsIdempotentAndDispatchFailsClosed(t *testing.T) {
	server, err := OpenServer(t.TempDir(), "", func() int64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	panicked := make(chan bool, 1)
	go func() {
		defer func() { panicked <- recover() != nil }()
		server.Close()
		server.Close()
	}()
	select {
	case p := <-panicked:
		if p {
			t.Fatal("a repeated Close panicked; shutdown must be idempotent")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Close blocked")
	}
	result := make(chan error, 1)
	go func() {
		_, err := server.dispatch("input", "a.md", "after close")
		result <- err
	}()
	select {
	case err := <-result:
		if err == nil {
			t.Fatal("a dispatch after Close must fail closed, not silently succeed")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a dispatch after Close hangs forever (single-writer channel abandoned)")
	}
}

func TestAttackMalformedJournalFailsClosed(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"bad_json", "{\n"},
		{"unknown_kind", `{"v":2,"kind":"bogus"}` + "\n"},
		{"wrong_version", `{"v":1,"kind":"snapshot"}` + "\n"},
		{"valid_then_bad", `{"v":2,"kind":"confirm","decision":"x"}` + "\n" + "{\n"},
		{"oversized_line", strings.Repeat("x", 8*1024*1024+1) + "\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, JournalFile)
			if err := os.WriteFile(path, []byte(tc.body), 0o644); err != nil {
				t.Fatal(err)
			}
			if j, err := OpenJournal(path); err == nil {
				t.Fatalf("a malformed journal must fail closed, got a journal with %d snapshots", len(j.Snapshots()))
			}
		})
	}
}

func TestAttackMalformedRegistryFileIsTolerated(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		wantErr bool
	}{
		{"bad_json", "{", true},
		{"object_not_array", `{"id":"x"}`, true},
		{"json_null", "null", false},
		{"empty_array", "[]", false},
		{"collides_with_pre", `[{"ID":"tool.fetch@v1","Store":"user","Body":{"Kind":"atomic"}}]`, false},
		{"duplicate_ids", `[{"ID":"dup@v1","Store":"user","Body":{"Kind":"atomic"}},{"ID":"dup@v1","Store":"user","Body":{"Kind":"event_template"}}]`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "registry.json")
			if err := os.WriteFile(path, []byte(tc.raw), 0o644); err != nil {
				t.Fatal(err)
			}
			r := seedPreRegistry()
			err := r.LoadUser(path)
			if (err != nil) != tc.wantErr {
				t.Fatalf("LoadUser error = %v, wantErr = %v", err, tc.wantErr)
			}
			if err != nil {
				return
			}
			if _, err := r.All(); err != nil {
				t.Fatalf("a tolerated registry file must still yield a consistent merged view: %v", err)
			}
		})
	}
}

func TestAttackRegistrationPathCannotInjectUncredentialedExternal(t *testing.T) {
	ts, server := testHTTPServer(t)
	cases := []struct {
		name    string
		channel string
		authRef string
	}{
		{"empty-credential", "external", ""},
		{"blank-credential", "external", "   "},
		{"uppercase-channel", "EXTERNAL", ""},
		{"padded-channel", "  External  ", ""},
		{"tab-credential", "external", "\t\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			id := "attack.injected." + tc.name + "@v1"
			form := url.Values{
				"tier":     {"T3"},
				"id":       {id},
				"channel":  {tc.channel},
				"auth_ref": {tc.authRef},
				"effect":   {"api_call"},
			}
			if code := attackPost(ts.URL+"/ui/registry/register", form); code != http.StatusOK {
				t.Fatalf("register status = %d", code)
			}
			if _, ok := server.Registry.GetUser(id); ok {
				t.Fatal("an external T3 without a credential reached the user table")
			}
			if code := attackPost(ts.URL+"/ui/registry/confirm", url.Values{
				"decision": {"authorize"}, "tier": {"T3"}, "id": {id},
				"channel": {tc.channel}, "auth_ref": {tc.authRef},
			}); code != http.StatusOK {
				t.Fatalf("confirm status = %d", code)
			}
			if _, ok := server.Registry.GetUser(id); ok {
				t.Fatal("a direct confirm POST bypassed the credential gate")
			}
		})
	}
	for _, channel := range []string{"external", " EXTERNAL ", "ExTeRnAl"} {
		blocked := Manifest{
			ID: "blocked@v1", Store: "user",
			Body: Body{Kind: "event_template", Channel: channel,
				AuthConfirm: "preauthorized"},
		}
		if d := decideEmission(blocked, Settings{}, false); d.Permit {
			t.Fatalf("an external effect without a credential must stay barred, got %+v", d)
		}
	}
}

func TestAttackConcurrentPersistNeverTruncates(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "registry.json")
	r := seedPreRegistry()
	const writers = 24
	for i := 0; i < writers; i++ {
		if err := r.RegisterUser(Manifest{
			ID: fmt.Sprintf("persist.%02d@v1", i), Store: "user", Body: Body{Kind: "atomic"},
		}); err != nil {
			t.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	errs := make(chan error, writers)
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := r.SaveUser(path); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("concurrent SaveUser failed: %v", err)
	}
	reloaded := seedPreRegistry()
	if err := reloaded.LoadUser(path); err != nil {
		t.Fatalf("a concurrently written registry file must stay parseable: %v", err)
	}
	all, err := reloaded.All()
	if err != nil {
		t.Fatal(err)
	}
	wantAll := writers + preManifestCount()
	if len(all) != wantAll {
		t.Fatalf("a concurrent persist lost entries: %d, want %d", len(all), wantAll)
	}
}

func TestAttackManifestFieldsAreEscapedInTheUI(t *testing.T) {
	ts, _ := testHTTPServer(t)
	payload := `<script>alert(1)</script>@v1`
	form := url.Values{
		"tier":        {"T0"},
		"id":          {payload},
		"abstraction": {`<img src=x onerror=alert(2)>`},
	}
	resp, err := http.PostForm(ts.URL+"/ui/registry/register", form)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	page, err := http.Get(ts.URL + "/ui/registry")
	if err != nil {
		t.Fatal(err)
	}
	defer page.Body.Close()
	raw, err := io.ReadAll(page.Body)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("<script>alert(1)</script>")) || bytes.Contains(raw, []byte("<img src=x onerror=")) {
		t.Fatal("a manifest field reached the DOM unescaped")
	}
	if !bytes.Contains(raw, []byte("&lt;script&gt;")) {
		t.Fatalf("the escaped payload is missing from the rendered page, got %q", raw)
	}
}

func TestAttackOversizedFormIsRejected(t *testing.T) {
	ts, _ := testHTTPServer(t)
	cases := []struct {
		name  string
		value string
		want  int
	}{
		{"below_limit", strings.Repeat("a", 50000), http.StatusOK},
		{"above_limit", strings.Repeat("a", maxRequestBody), http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			form := url.Values{
				"tier":   {"T0"},
				"id":     {tc.name + "@v1"},
				"params": {"payload=" + tc.value},
			}
			resp, err := http.PostForm(ts.URL+"/ui/registry/register", form)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.want {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.want)
			}
		})
	}
}

func TestAttackBulkRegistryLoadStaysConsistent(t *testing.T) {
	dir := t.TempDir()
	const n = 1000
	list := make([]Manifest, 0, n)
	for i := 0; i < n; i++ {
		list = append(list, Manifest{
			ID:    fmt.Sprintf("bulk.%04d@v1", i),
			Store: "user",
			Body:  Body{Kind: "atomic", Params: map[string]any{"i": fmt.Sprint(i)}},
		})
	}
	src := filepath.Join(dir, "registry.json")
	attackWriteRegistry(t, src, list)
	r := seedPreRegistry()
	if err := r.LoadUser(src); err != nil {
		t.Fatal(err)
	}
	all, err := r.All()
	if err != nil {
		t.Fatal(err)
	}
	wantAll := n + preManifestCount()
	if len(all) != wantAll {
		t.Fatalf("merged view has %d entries, want %d", len(all), wantAll)
	}
	if got := len(r.Filter("bulk.0999", "", "")); got != 1 {
		t.Fatalf("Filter on a bulk-loaded id returned %d rows, want 1", got)
	}
	out := filepath.Join(dir, "out.json")
	if err := r.SaveUser(out); err != nil {
		t.Fatal(err)
	}
	again := seedPreRegistry()
	if err := again.LoadUser(out); err != nil {
		t.Fatal(err)
	}
	all2, err := again.All()
	if err != nil {
		t.Fatal(err)
	}
	if len(all2) != len(all) {
		t.Fatalf("a persist/reload round trip changed the entry count: %d -> %d", len(all), len(all2))
	}
}

func attackPost(url string, values url.Values) int {
	resp, err := http.PostForm(url, values)
	if err != nil {
		return -1
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}

func TestAttackMixedConcurrentLoadPreservesInvariants(t *testing.T) {
	server, err := OpenServer(t.TempDir(), "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	ts := httptest.NewServer(server.handler())
	defer ts.Close()

	seed := url.Values{
		"tier":    {"T3"},
		"id":      {"attack.seed@v1"},
		"channel": {"local"},
		"effect":  {"ui.write"},
		"target":  {"ui.assay@v1"},
	}
	if code := attackPost(ts.URL+"/ui/registry/register", seed); code != http.StatusOK {
		t.Fatalf("seeding the emit target returned %d", code)
	}

	const workers, rounds = 16, 8
	var wg sync.WaitGroup
	problems := make(chan string, workers*rounds*4)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for r := 0; r < rounds; r++ {
				id := fmt.Sprintf("attack.tool.%02d.%02d@v1", w, r)
				form := url.Values{"tier": {"T0"}, "id": {id}, "abstraction": {"load"}}
				if code := attackPost(ts.URL+"/ui/registry/register", form); code != http.StatusOK {
					problems <- fmt.Sprintf("register %s: %d", id, code)
				}
				if code := attackPost(ts.URL+"/ui/registry/emit", url.Values{"id": {"attack.seed@v1"}}); code != http.StatusOK {
					problems <- fmt.Sprintf("emit: %d", code)
				}
				if code := attackPost(ts.URL+"/ui/edit/save", url.Values{"path": {"shared.md"}, "body": {fmt.Sprintf("v-%02d-%02d\n", w, r)}}); code != http.StatusOK {
					problems <- fmt.Sprintf("edit: %d", code)
				}
				if code := attackPost(ts.URL+"/ui/registry/tombstone", url.Values{"id": {id}}); code != http.StatusOK {
					problems <- fmt.Sprintf("tombstone %s: %d", id, code)
				}
				if _, err := server.Registry.All(); err != nil {
					problems <- fmt.Sprintf("All: %v", err)
				}
				_ = server.Registry.Filter("", "", "")
				_ = server.Journal.Verify(nil)
			}
		}(w)
	}
	wg.Wait()
	close(problems)
	for p := range problems {
		t.Error(p)
	}

	if res := server.Journal.Verify(nil); !res.OK() {
		t.Fatalf("the frame chain lost integrity under mixed load: %+v", res.Issues)
	}
	if !reflect.DeepEqual(server.Journal.Projected(), server.Journal.Rebuild()) {
		t.Fatal("the projected world diverged from an independent rebuild under load")
	}
	frames := server.Journal.Snapshots()
	children := map[string]int{}
	for i, f := range frames {
		if i > 0 && f.Parent != frames[i-1].ID {
			t.Fatalf("frame %d forked from the chain under load", i)
		}
		if f.Parent != "" {
			children[f.Parent]++
		}
	}
	for parent, count := range children {
		if count > 1 {
			t.Fatalf("parent %s has %d children under load", ShortID(parent), count)
		}
	}
	live, err := server.Registry.All()
	if err != nil {
		t.Fatalf("the live registry is inconsistent after load: %v", err)
	}
	disk := seedPreRegistry()
	if err := disk.LoadUser(server.RegistryPath); err != nil {
		t.Fatalf("the persisted registry is unreadable after load: %v", err)
	}
	onDisk, err := disk.All()
	if err != nil {
		t.Fatal(err)
	}
	if len(onDisk) != len(live) {
		t.Fatalf("memory and disk diverged under load: %d live vs %d persisted", len(live), len(onDisk))
	}
}
