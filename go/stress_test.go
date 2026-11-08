package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func stressChain(n int) []SnapshotRecord {
	files := map[string]string{"doc.md": "blob-v0"}
	frames := []SnapshotRecord{{
		V: FormatVersion, Kind: KindSnapshot,
		ID: SnapshotID("", files), Parent: "", At: 1,
		Origin: "seed", Files: files,
	}}
	cur := files["doc.md"]
	for i := 1; i < n; i++ {
		next := fmt.Sprintf("blob-v%d", i)
		forward := []Change{{Path: "doc.md", Before: cur, After: next}}
		backward := []Change{{Path: "doc.md", Before: next, After: cur}}
		parent := frames[len(frames)-1].ID
		instruction := fmt.Sprintf("edit doc.md step %d", i)
		frames = append(frames, SnapshotRecord{
			V: FormatVersion, Kind: KindSnapshot,
			ID: DeltaID(parent, forward, backward, instruction), Parent: parent, At: 1,
			Origin: "edit", Instruction: instruction, Forward: forward, Backward: backward,
		})
		cur = next
	}
	return frames
}

func TestStressLongFrameChainStaysLinear(t *testing.T) {
	const n = 1200
	frames := stressChain(n)
	j := &Journal{snapshots: frames}
	for _, f := range frames {
		j.applyFrame(f)
	}
	if res := j.Verify(nil); !res.OK() {
		t.Fatalf("a %d-frame chain must stay self-consistent: %+v", n, res.Issues)
	}
	all := j.FrameFilesAll()
	if len(all) != n {
		t.Fatalf("FrameFilesAll returned %d worlds for %d frames", len(all), n)
	}
	for target := 0; target < n; target++ {
		got, _, err := j.Seek(target)
		if err != nil {
			t.Fatalf("Seek(%d): %v", target, err)
		}
		if !reflect.DeepEqual(got, all[target]) {
			t.Fatalf("Seek(%d) diverged from FrameFilesAll", target)
		}
	}
	if got, want := j.Projected()["doc.md"], fmt.Sprintf("blob-v%d", n-1); got != want {
		t.Fatalf("projected head = %q, want %q", got, want)
	}
	if !reflect.DeepEqual(j.Rebuild(), j.Projected()) {
		t.Fatal("an independent rebuild diverged from the projected world on a long chain")
	}
	last, _, err := j.Seek(n - 1)
	if err != nil || last["doc.md"] != fmt.Sprintf("blob-v%d", n-1) {
		t.Fatalf("seeking the chain head failed: %v / %v", err, last)
	}
}

func TestStressMalformedFramesAreDetected(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*SnapshotRecord)
		code   string
	}{
		{"broken-parent", func(f *SnapshotRecord) { f.Parent = "deadbeef" }, IssueParent},
		{"forged-id", func(f *SnapshotRecord) { f.ID = strings.Repeat("0", 64) }, IssueCommitment},
		{"inverse-length", func(f *SnapshotRecord) { f.Backward = nil }, IssueInverse},
		{"inverse-content", func(f *SnapshotRecord) {
			f.Backward = []Change{{Path: f.Forward[0].Path, Before: "wrong", After: "wrong"}}
		}, IssueInverse},
		{"forward-before", func(f *SnapshotRecord) {
			f.Forward = []Change{{Path: f.Forward[0].Path, Before: "impossible", After: f.Forward[0].After}}
		}, IssueBefore},
		{"core-path", func(f *SnapshotRecord) {
			f.Forward = []Change{{Path: "go/store.go", Before: "", After: "x"}}
		}, IssueCoreCode},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			frames := stressChain(24)
			tc.mutate(&frames[12])
			j := &Journal{snapshots: frames}
			for _, f := range frames {
				j.applyFrame(f)
			}
			res := j.Verify([]string{"go"})
			found := false
			for _, issue := range res.Issues {
				if issue.Code == tc.code {
					found = true
				}
			}
			if !found {
				t.Fatalf("a tampered frame must report %q, got %+v", tc.code, res.Issues)
			}
		})
	}
}

func TestStressConcurrentCASOnlyOneWriterWins(t *testing.T) {
	server, err := OpenServer(t.TempDir(), "", func() int64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	latest, ok := server.Journal.LatestSnapshot()
	if !ok {
		t.Fatal("no seed checkpoint")
	}
	const n = 32
	committed := make(chan int, n)
	stale := make(chan int, n)
	failed := make(chan error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := server.dispatchAt("input", "cas.md", fmt.Sprintf("write %02d\n", i), latest.ID)
			switch {
			case err == nil:
				committed <- i
			case errors.Is(err, errSuperseded):
				stale <- i
			default:
				failed <- err
			}
		}(i)
	}
	wg.Wait()
	close(committed)
	close(stale)
	close(failed)
	for err := range failed {
		t.Errorf("unexpected dispatch error: %v", err)
	}
	if len(committed) != 1 || len(stale) != n-1 {
		t.Fatalf("CAS must admit exactly one writer: %d committed, %d stale", len(committed), len(stale))
	}
	if got := len(server.Journal.Snapshots()); got != 2 {
		t.Fatalf("CAS must append exactly one frame, got %d", got)
	}
	if res := server.Journal.Verify(nil); !res.OK() {
		t.Fatalf("the frame chain broke under a CAS stampede: %+v", res.Issues)
	}
}

func TestStressRegistryCOWUnderConcurrentReaders(t *testing.T) {
	r := seedPreRegistry()
	const writers = 40
	var wg sync.WaitGroup
	problems := make(chan string, writers*4)
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprintf("stress.tool.%02d@v1", i)
			if err := r.RegisterUser(Manifest{ID: id, Store: "user", Body: Body{Kind: "atomic"}}); err != nil {
				problems <- fmt.Sprintf("register %s: %v", id, err)
			}
			if _, err := r.Lookup(id); err != nil {
				problems <- fmt.Sprintf("lookup %s: %v", id, err)
			}
			if _, err := r.All(); err != nil {
				problems <- fmt.Sprintf("All: %v", err)
			}
			if got := len(r.Filter("stress.tool", "", "")); got == 0 {
				problems <- "Filter lost committed entries"
			}
		}(i)
	}
	wg.Wait()
	close(problems)
	for p := range problems {
		t.Error(p)
	}
	all, err := r.All()
	if err != nil {
		t.Fatal(err)
	}
	wantAll := writers + preManifestCount()
	if len(all) != wantAll {
		t.Fatalf("the registry lost a concurrent commit: %d entries, want %d", len(all), wantAll)
	}
}

func TestStressSameIDRaceAdmitsOneWinner(t *testing.T) {
	r := seedPreRegistry()
	const n = 24
	won := make(chan int, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			m := Manifest{ID: "race.same@v1", Store: "user", Body: Body{Kind: "atomic", Abstraction: fmt.Sprint(i)}}
			if err := r.RegisterUser(m); err == nil {
				won <- i
			}
		}(i)
	}
	wg.Wait()
	close(won)
	if len(won) != 1 {
		t.Fatalf("append-only must admit exactly one writer for a colliding id, got %d", len(won))
	}
	if got, ok := r.GetUser("race.same@v1"); !ok || got.Store != "user" {
		t.Fatalf("the winning manifest must be intact, got %+v / %v", got, ok)
	}
}

func TestStressFormBoundaryAtLimit(t *testing.T) {
	ts, _ := testHTTPServer(t)
	prefix := "tier=T0&id=boundary@v1&params="
	cases := []struct {
		name string
		size int
		want int
	}{
		{"exactly_at_limit", maxRequestBody - len(prefix), http.StatusOK},
		{"one_byte_over", maxRequestBody - len(prefix) + 1, http.StatusBadRequest},
		{"far_over", maxRequestBody * 2, http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := prefix + strings.Repeat("a", tc.size)
			resp, err := http.Post(ts.URL+"/ui/registry/register", "application/x-www-form-urlencoded", strings.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			_, _ = io.Copy(io.Discard, resp.Body)
			if resp.StatusCode != tc.want {
				t.Fatalf("body of %d bytes: status = %d, want %d", len(body), resp.StatusCode, tc.want)
			}
		})
	}
}

func TestStressConcurrentCloseAndDispatchNeverPanics(t *testing.T) {
	server, err := OpenServer(t.TempDir(), "", func() int64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	const n = 24
	panics := make(chan any, n)
	done := make(chan struct{}, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			defer func() {
				if p := recover(); p != nil {
					panics <- p
				}
			}()
			if i%3 == 0 {
				server.Close()
			} else {
				_, _ = server.dispatch("input", "shared.md", fmt.Sprintf("v%d\n", i))
			}
			done <- struct{}{}
		}(i)
	}
	wg.Wait()
	close(panics)
	close(done)
	for p := range panics {
		t.Errorf("concurrent shutdown panicked: %v", p)
	}
	if len(done) != n {
		t.Fatalf("%d of %d goroutines hung during shutdown", n-len(done), n)
	}
}

func TestStressWorldKeyRejectsTraversal(t *testing.T) {
	for _, name := range []string{
		"", ".hidden", "..", "../secret", "..\\secret", "a\\b.md",
		"with\x00nul", "/absolute.md", "x/../../etc/passwd",
	} {
		if err := checkWorldPath(name); err == nil {
			t.Errorf("world key %q must be rejected", name)
		}
	}
	for _, name := range []string{"a.md", "notes-2026.txt", "x.y.md", "README", "sub/dir/file.go"} {
		if err := checkWorldPath(name); err != nil {
			t.Errorf("world key %q must be allowed: %v", name, err)
		}
	}
}

func TestStressRepeatedHTTPLoadKeepsTheJournalVerifiable(t *testing.T) {
	server, err := OpenServer(t.TempDir(), "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	ts := httptest.NewServer(server.handler())
	defer ts.Close()
	const workers, rounds = 12, 12
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for r := 0; r < rounds; r++ {
				form := url.Values{
					"path": {"shared.md"},
					"body": {fmt.Sprintf("w%02d-r%02d\n", w, r)},
				}
				if code := attackPost(ts.URL+"/ui/edit/save", form); code != http.StatusOK {
					t.Errorf("edit under load: %d", code)
				}
			}
		}(w)
	}
	wg.Wait()
	if res := server.Journal.Verify(nil); !res.OK() {
		t.Fatalf("the journal lost integrity under repeated edits: %+v", res.Issues)
	}
	if !reflect.DeepEqual(server.Journal.Projected(), server.Journal.Rebuild()) {
		t.Fatal("projected and rebuilt worlds diverged under repeated edits")
	}
	frames := server.Journal.Snapshots()
	for i := 1; i < len(frames); i++ {
		if frames[i].Parent != frames[i-1].ID {
			t.Fatalf("frame %d forked under repeated edits", i)
		}
	}
	if len(frames) < 2 {
		t.Fatal("repeated edits must append frames")
	}
}
