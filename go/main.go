// Reassay Go skeleton — the smallest runnable shape of the closed loop.
//
// Scope: snapshot -> fork -> swap_tool -> rerun -> diff -> attribution.
// Deliberately absent: statistics, selection, UI faces, model backends.
// Pure standard library; the UI is embedded so the build is one binary.

package main

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"
)

//go:embed static/index.html
var embedded embed.FS

// ---------- Content-addressed object store ----------

type Store struct{ blobs map[string][]byte }

func NewStore() *Store { return &Store{blobs: map[string][]byte{}} }

func (s *Store) Put(b []byte) string {
	h := sha256.Sum256(b)
	id := hex.EncodeToString(h[:])
	if _, ok := s.blobs[id]; !ok {
		cp := make([]byte, len(b))
		copy(cp, b)
		s.blobs[id] = cp
	}
	return id
}

// ---------- Snapshot ----------

type Snapshot struct {
	ID     string            `json:"id"`
	Parent string            `json:"parent"`
	At     int64             `json:"at"`
	Files  map[string]string `json:"files"`
}

func (s Snapshot) Fingerprint() string {
	keys := make([]string, 0, len(s.Files))
	for k := range s.Files {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(s.Files[k])
		b.WriteByte('\n')
	}
	h := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(h[:8])
}

// ---------- Tools and grants ----------

type Tool interface {
	Capability() string
	Version() string
	Run(input string) (string, error)
}

type ReadV1 struct{}

func (ReadV1) Capability() string { return "read" }
func (ReadV1) Version() string    { return "read@1" }
func (ReadV1) Run(in string) (string, error) {
	return "v1:" + in, nil
}

type ReadV2 struct{}

func (ReadV2) Capability() string { return "read" }
func (ReadV2) Version() string    { return "read@2" }
func (ReadV2) Run(in string) (string, error) {
	return "v2:" + strings.ToUpper(in), nil
}

type Grant struct {
	Capability string `json:"capability"`
	Version    string `json:"version"`
	IssuedAt   int64  `json:"issued_at"`
	IssuedBy   string `json:"issued_by"`
}

// Authorize checks version, time window and temporal causality separately.
func (g Grant) Authorize(t Tool, checkpointAt int64) error {
	if g.Capability != t.Capability() {
		return fmt.Errorf("no_grant: capability mismatch")
	}
	if g.Version != t.Version() {
		return fmt.Errorf("no_grant: grant covers %s, tool is %s", g.Version, t.Version())
	}
	if g.IssuedAt > checkpointAt {
		return fmt.Errorf("not_causal: grant issued after the checkpoint it explains")
	}
	if g.IssuedBy == "" {
		return fmt.Errorf("no_grant: a new implementation needs an approver")
	}
	return nil
}

// ---------- Virtual emitter: origin 0 + relative delta ----------

type Event struct {
	Origin  int    `json:"origin"`
	Delta   int    `json:"delta"`
	Kind    string `json:"kind"`
	Payload string `json:"payload"`
}

type Emitter struct{ events []Event }

func (e *Emitter) Raise(delta int, kind, payload string) {
	e.events = append(e.events, Event{Origin: 0, Delta: delta, Kind: kind, Payload: payload})
}

// ---------- Fork: manifest reference, never a full copy ----------

type Fork struct {
	BaseID   string
	Store    *Store
	Snapshot Snapshot
	Tool     Tool
	Emitter  *Emitter
}

func OpenFork(base Snapshot, store *Store) *Fork {
	return &Fork{
		BaseID: base.ID,
		Store:  store,
		Snapshot: Snapshot{
			ID:     "fork-of-" + base.ID,
			Parent: base.ID,
			At:     base.At,
			Files:  map[string]string{},
		},
		Emitter: &Emitter{},
	}
}

// ---------- The closed loop ----------

type DiffRow struct {
	Path   string `json:"path"`
	Parent string `json:"parent"`
	Fork   string `json:"fork"`
}

type Conclusion struct {
	Claim       string    `json:"claim"`
	Diverged    bool      `json:"diverged"`
	Diff        []DiffRow `json:"diff"`
	Attribution []string  `json:"attribution"`
	Schedule    []Event   `json:"schedule"`
}

// Validate is where "attribution != selection" becomes a check, not a comment.
func (c Conclusion) Validate() error {
	if c.Claim != "attribution" {
		return fmt.Errorf("claim %q rejected: fork output may only attribute", c.Claim)
	}
	return nil
}

func RunBacktest(base Snapshot, parentTool, newTool Tool, grant Grant, store *Store) (Conclusion, error) {
	if err := grant.Authorize(newTool, base.At); err != nil {
		return Conclusion{}, err
	}
	fork := OpenFork(base, store)
	fork.Tool = newTool

	// Both arms start from the same checkpoint and see the same input sequence.
	// A read tool's output is the sample of external input; that is enough for MVP.
	inputs := []string{"a.md", "b.md", "c.md"}
	parentObs := map[string]string{}
	forkObs := map[string]string{}
	for i, in := range inputs {
		p, err := parentTool.Run(in)
		if err != nil {
			return Conclusion{}, err
		}
		f, err := fork.Tool.Run(in)
		if err != nil {
			return Conclusion{}, err
		}
		parentObs[in] = store.Put([]byte(p))
		forkObs[in] = store.Put([]byte(f))
		fork.Emitter.Raise(i+1, "OBSERVATION", forkObs[in])
		fork.Snapshot.Files[in] = forkObs[in]
	}

	// Divergence is judged by content fingerprint, not by "which file changed".
	var diff []DiffRow
	for _, in := range inputs {
		if parentObs[in] != forkObs[in] {
			diff = append(diff, DiffRow{Path: in, Parent: parentObs[in], Fork: forkObs[in]})
		}
	}
	c := Conclusion{
		Claim:    "attribution",
		Diverged: len(diff) > 0,
		Diff:     diff,
		Schedule: fork.Emitter.events,
	}
	if len(diff) > 0 {
		c.Attribution = append(c.Attribution, fmt.Sprintf(
			"difference is attributable to swapping %s -> %s on capability %s",
			parentTool.Version(), newTool.Version(), newTool.Capability()))
	}
	if err := c.Validate(); err != nil {
		return Conclusion{}, err
	}
	return c, nil
}

// ---------- Demo fixtures ----------

func demoBase() Snapshot {
	return Snapshot{
		ID: "snap-0001",
		At: time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC).Unix(),
		Files: map[string]string{},
	}
}

func demoGrant() Grant {
	return Grant{
		Capability: "read",
		Version:    "read@2",
		IssuedAt:   time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC).Unix(),
		IssuedBy:   "human:web",
	}
}

func runSmoke() error {
	base := demoBase()
	c, err := RunBacktest(base, ReadV1{}, ReadV2{}, demoGrant(), NewStore())
	if err != nil {
		return err
	}
	out, _ := json.MarshalIndent(c, "", "  ")
	fmt.Println("snapshot -> fork -> swap_tool -> rerun -> diff -> attribution")
	fmt.Println(string(out))

	// The runtime gives evidence, never a verdict about which tool is better.
	c.Claim = "selection"
	if err := c.Validate(); err == nil {
		return fmt.Errorf("claim=selection must be rejected")
	}
	fmt.Println("claim=selection rejected: OK")

	// A grant issued after the checkpoint must not explain that checkpoint.
	late := demoGrant()
	late.IssuedAt = base.At + 1
	if err := late.Authorize(ReadV2{}, base.At); err == nil {
		return fmt.Errorf("not_causal must be enforced")
	}
	fmt.Println("not_causal enforced: OK")
	return nil
}

func main() {
	smoke := flag.Bool("smoke", false, "run one closed loop and exit")
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	flag.Parse()

	if *smoke {
		if err := runSmoke(); err != nil {
			log.Fatal(err)
		}
		return
	}

	sub, err := fs.Sub(embedded, "static")
	if err != nil {
		log.Fatal(err)
	}
	http.Handle("/", http.FileServer(http.FS(sub)))
	http.HandleFunc("/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true,"face":"go-skeleton"}`)
	})
	http.HandleFunc("/v1/backtests", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		c, err := RunBacktest(demoBase(), ReadV1{}, ReadV2{}, demoGrant(), NewStore())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(c); err != nil {
			log.Print(err)
		}
	})
	log.Printf("reassay-go listening on http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}
