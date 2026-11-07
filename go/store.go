package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const FormatVersion = 2

const (
	FormatFile  = "format.json"
	JournalFile = "journal.jsonl"
)

var (
	ErrNoBlob      = errors.New("no_such_blob")
	ErrCorrupt     = errors.New("corrupt_object")
	ErrFormat      = errors.New("unsupported_format")
	ErrBadRecord   = errors.New("bad_record")
	ErrMissingPin  = errors.New("missing_pinned_input")
	ErrMixedInput  = errors.New("mixed_input")
	ErrSameTool    = errors.New("no_variable_changed")
	ErrClaim       = errors.New("claim_rejected")
	ErrNotReplay   = errors.New("not_a_replay")
	ErrUnknownVar  = errors.New("unknown_variant")
	ErrUnsupported = errors.New("not_implemented")
)

type Format struct {
	FormatVersion int    `json:"format_version"`
	Product       string `json:"product"`
	CreatedAt     int64  `json:"created_at"`
}

type Store struct {
	root string
}

func OpenStore(root string) (*Store, error) {
	objects := filepath.Join(root, "objects")
	if err := os.MkdirAll(objects, 0o755); err != nil {
		return nil, fmt.Errorf("create object dir: %w", err)
	}

	path := filepath.Join(root, FormatFile)
	raw, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		format := Format{FormatVersion: FormatVersion, Product: "reassay", CreatedAt: time.Now().Unix()}
		if err := writeJSONAtomic(path, format); err != nil {
			return nil, fmt.Errorf("write %s: %w", FormatFile, err)
		}
	case err != nil:
		return nil, err
	default:
		var format Format
		if err := json.Unmarshal(raw, &format); err != nil {
			return nil, fmt.Errorf("%w: %s is not JSON: %v", ErrFormat, FormatFile, err)
		}
		if format.FormatVersion != FormatVersion {
			return nil, fmt.Errorf("%w: on disk v%d, this build reads v%d",
				ErrFormat, format.FormatVersion, FormatVersion)
		}
	}
	return &Store{root: root}, nil
}

func (s *Store) Root() string { return s.root }

func (s *Store) ObjectPath(id string) string {
	if len(id) < 2 {
		return filepath.Join(s.root, "objects", id)
	}
	return filepath.Join(s.root, "objects", id[:2], id)
}

func (s *Store) Put(b []byte) (string, error) {
	sum := sha256.Sum256(b)
	id := hex.EncodeToString(sum[:])

	path := s.ObjectPath(id)
	if _, err := os.Stat(path); err == nil {
		return id, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := writeFileAtomic(path, b); err != nil {
		return "", err
	}
	return id, nil
}

func validBlobID(id string) bool {
	if len(id) != 64 {
		return false
	}
	for _, c := range id {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func (s *Store) Get(id string) ([]byte, error) {
	if !validBlobID(id) {
		return nil, fmt.Errorf("%w: invalid blob id %q", ErrCorrupt, id)
	}
	b, err := os.ReadFile(s.ObjectPath(id))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", ErrNoBlob, id)
	}
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(b)
	if got := hex.EncodeToString(sum[:]); got != id {
		return nil, fmt.Errorf("%w: %s hashes to %s", ErrCorrupt, id, got)
	}
	return b, nil
}

func (s *Store) Has(id string) bool {
	if !validBlobID(id) {
		return false
	}
	_, err := os.Stat(s.ObjectPath(id))
	return err == nil
}

type recordHeader struct {
	V    int    `json:"v"`
	Kind string `json:"kind"`
}

type Change struct {
	Path   string `json:"path"`
	Before string `json:"before,omitempty"`
	After  string `json:"after,omitempty"`
}

func (c Change) Invert() Change { return Change{Path: c.Path, Before: c.After, After: c.Before} }

type SnapshotRecord struct {
	V           int               `json:"v"`
	Kind        string            `json:"kind"`
	ID          string            `json:"id"`
	Parent      string            `json:"parent"`
	At          int64             `json:"at"`
	Origin      string            `json:"origin"`
	Instruction string            `json:"instruction,omitempty"`
	Files       map[string]string `json:"files,omitempty"`
	Forward     []Change          `json:"forward,omitempty"`
	Backward    []Change          `json:"backward,omitempty"`
}

type RunRecord struct {
	V           int           `json:"v"`
	Kind        string        `json:"kind"`
	RunID       string        `json:"run_id"`
	Checkpoint  string        `json:"checkpoint"`
	Arm         string        `json:"arm"`
	Tool        string        `json:"tool"`
	Capability  string        `json:"capability"`
	Mode        Mode          `json:"mode"`
	InputOrigin string        `json:"input_origin"`
	Samples     []Observation `json:"samples"`
	At          int64         `json:"at"`
}

type ConclusionRecord struct {
	V          int        `json:"v"`
	Kind       string     `json:"kind"`
	RunID      string     `json:"run_id"`
	Conclusion Conclusion `json:"conclusion"`
	At         int64      `json:"at"`
}

type ConfirmRecord struct {
	V        int    `json:"v"`
	Kind     string `json:"kind"`
	Template string `json:"template,omitempty"`
	Channel  string `json:"channel,omitempty"`
	Target   string `json:"target,omitempty"`
	AuthRef  string `json:"auth_ref,omitempty"`
	Decision string `json:"decision"`
	Note     string `json:"note,omitempty"`
	At       int64  `json:"at"`
}

type EmissionRecord struct {
	V        int    `json:"v"`
	Kind     string `json:"kind"`
	Template string `json:"template"`
	Channel  string `json:"channel"`
	Target   string `json:"target,omitempty"`
	AuthRef  string `json:"auth_ref,omitempty"`
	Level    string `json:"level"`
	Permit   bool   `json:"permit"`
	Reason   string `json:"reason,omitempty"`
	Scope    string `json:"scope,omitempty"`
	At       int64  `json:"at"`
}

const (
	KindSnapshot   = "snapshot"
	KindRun        = "run"
	KindGrant      = "grant"
	KindConclusion = "conclusion"
	KindConfirm    = "confirm"
	KindEmission   = "emission"
)

type Journal struct {
	path string
	mu   sync.Mutex

	// onCheckpoint is invoked after a snapshot frame is appended (without mu
	// held) so the server can refresh the chain-outside trust anchor (P1).
	onCheckpoint func()

	snapshots   []SnapshotRecord
	runs        []RunRecord
	grants      []Grant
	conclusions []ConclusionRecord
	confirms    []ConfirmRecord
	emissions   []EmissionRecord

	projected map[string]string
}

func applyChange(files map[string]string, change Change) {
	if change.After == "" {
		delete(files, change.Path)
		return
	}
	files[change.Path] = change.After
}

func (j *Journal) applyFrame(frame SnapshotRecord) {
	if j.projected == nil {
		j.projected = map[string]string{}
	}
	if frame.Files != nil {
		j.projected = make(map[string]string, len(frame.Files))
		for key, blob := range frame.Files {
			j.projected[key] = blob
		}
		return
	}
	for _, change := range frame.Forward {
		applyChange(j.projected, change)
	}
}

func (j *Journal) Projected() map[string]string {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make(map[string]string, len(j.projected))
	for key, blob := range j.projected {
		out[key] = blob
	}
	return out
}

type SeekPlan struct {
	Anchor int
	Target int
	Dir    string
	Steps  int
}

func copyFiles(files map[string]string) map[string]string {
	out := make(map[string]string, len(files))
	for key, blob := range files {
		out[key] = blob
	}
	return out
}

func (j *Journal) nearestCheckpoints(target int) (int, int) {
	before, after := -1, -1
	for i, frame := range j.snapshots {
		if frame.Files == nil {
			continue
		}
		if i <= target {
			before = i
		} else if after == -1 {
			after = i
		}
	}
	return before, after
}

func (j *Journal) replayForward(from, target int) map[string]string {
	out := copyFiles(j.snapshots[from].Files)
	for i := from + 1; i <= target; i++ {
		for _, change := range j.snapshots[i].Forward {
			applyChange(out, change)
		}
	}
	return out
}

func (j *Journal) replayBackward(from, target int) map[string]string {
	out := copyFiles(j.snapshots[from].Files)
	for i := from; i > target; i-- {
		for _, change := range j.snapshots[i].Backward {
			applyChange(out, change)
		}
	}
	return out
}

func (j *Journal) seekLocked(target int) (map[string]string, SeekPlan, error) {
	if target < 0 || target >= len(j.snapshots) {
		return nil, SeekPlan{}, fmt.Errorf("frame %d out of range (0..%d)", target, len(j.snapshots)-1)
	}
	before, after := j.nearestCheckpoints(target)
	if before < 0 && after < 0 {
		return nil, SeekPlan{}, fmt.Errorf("no checkpoint in the chain")
	}
	if before >= 0 && (after < 0 || target-before <= after-target) {
		return j.replayForward(before, target),
			SeekPlan{before, target, "forward", target - before}, nil
	}
	return j.replayBackward(after, target),
		SeekPlan{after, target, "backward", after - target}, nil
}

func (j *Journal) Seek(target int) (map[string]string, SeekPlan, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.seekLocked(target)
}

func (j *Journal) FrameFiles(index int) map[string]string {
	j.mu.Lock()
	defer j.mu.Unlock()
	files, _, err := j.seekLocked(index)
	if err != nil {
		return map[string]string{}
	}
	return files
}

func (j *Journal) FrameFilesAll() []map[string]string {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make([]map[string]string, len(j.snapshots))
	cur := map[string]string{}
	for i, frame := range j.snapshots {
		if frame.Files != nil {
			cur = copyFiles(frame.Files)
		} else {
			for _, change := range frame.Forward {
				applyChange(cur, change)
			}
		}
		out[i] = copyFiles(cur)
	}
	return out
}

type VerifyIssue struct {
	Frame  int
	Code   string
	Detail string
}

type VerifyResult struct {
	Frames    int
	Anchors   int
	Rebuilt   bool
	Issues    []VerifyIssue
	CorePaths []string
}

func (r VerifyResult) OK() bool { return len(r.Issues) == 0 }

const (
	IssueParent             = "parent_break"
	IssueCommitment         = "id_mismatch"
	IssueInverse            = "inverse_mismatch"
	IssueBefore             = "forward_before_mismatch"
	IssueAnchor             = "anchor_mismatch"
	IssueCheckpointConflict = "checkpoint_conflict"
	IssueRebuild            = "rebuild_divergence"
	IssueReplay             = "replay_divergence"
	IssueCoreCode           = "core_code_changed"
)

func frameCommitment(f SnapshotRecord) string {
	if f.Files != nil {
		return SnapshotID(f.Parent, f.Files)
	}
	return DeltaID(f.Parent, f.Forward, f.Backward, f.Instruction)
}

func (j *Journal) rebuildLocked() map[string]string {
	world := map[string]string{}
	for _, f := range j.snapshots {
		if f.Files != nil {
			world = copyFiles(f.Files)
			continue
		}
		for _, ch := range f.Forward {
			applyChange(world, ch)
		}
	}
	return world
}

func (j *Journal) Rebuild() map[string]string {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.rebuildLocked()
}

func sameFiles(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func protectedPath(path string, corePaths []string) bool {
	for _, p := range corePaths {
		if p == "" {
			continue
		}
		if path == p || strings.HasPrefix(path, strings.TrimSuffix(p, "/")+"/") {
			return true
		}
	}
	return false
}

func (j *Journal) Verify(corePaths []string) VerifyResult {
	j.mu.Lock()
	defer j.mu.Unlock()
	frames := j.snapshots
	res := VerifyResult{Frames: len(frames), CorePaths: append([]string{}, corePaths...)}
	if len(frames) == 0 {
		return res
	}
	add := func(frame int, code, detail string) {
		res.Issues = append(res.Issues, VerifyIssue{Frame: frame, Code: code, Detail: detail})
	}
	forward := make([]map[string]string, len(frames))
	checkpoints := []int{}
	cur := map[string]string{}
	for i, f := range frames {
		if want := frameCommitment(f); f.ID != want {
			add(i, IssueCommitment, fmt.Sprintf("id %s, content commits to %s", ShortID(f.ID), ShortID(want)))
		}
		if i > 0 && f.Parent != frames[i-1].ID {
			add(i, IssueParent, fmt.Sprintf("parent %s, previous %s", ShortID(f.Parent), ShortID(frames[i-1].ID)))
		}
		if len(f.Backward) != len(f.Forward) {
			add(i, IssueInverse, fmt.Sprintf("forward %d changes, backward %d", len(f.Forward), len(f.Backward)))
		} else {
			for k, ch := range f.Backward {
				if ch != f.Forward[k].Invert() {
					add(i, IssueInverse, fmt.Sprintf("change %d on %s", k, ch.Path))
					break
				}
			}
		}
		for _, ch := range f.Forward {
			if protectedPath(ch.Path, corePaths) {
				add(i, IssueCoreCode, ch.Path)
			}
			if cur[ch.Path] != ch.Before {
				add(i, IssueBefore, ch.Path)
			}
		}
		if f.Files != nil {
			checkpoints = append(checkpoints, i)
			if i > 0 && !sameFiles(cur, f.Files) {
				add(i, IssueAnchor, "checkpoint files differ from the world rebuilt from forward deltas")
			}
			if len(f.Forward) > 0 || len(f.Backward) > 0 {
				add(i, IssueCheckpointConflict, "checkpoint frame carries delta columns that replay would discard")
			}
			cur = copyFiles(f.Files)
		} else {
			for _, ch := range f.Forward {
				applyChange(cur, ch)
			}
		}
		forward[i] = copyFiles(cur)
	}
	verifySegment := func(from, to int) {
		back := copyFiles(forward[to])
		for i := to; i >= from; i-- {
			if !sameFiles(back, forward[i]) {
				add(i, IssueReplay, "backward replay disagrees with forward accumulation")
			}
			for _, ch := range frames[i].Backward {
				applyChange(back, ch)
			}
		}
	}
	start := 0
	for _, c := range checkpoints {
		if c > start {
			verifySegment(start, c-1)
		}
		start = c
	}
	verifySegment(start, len(frames)-1)
	res.Anchors = len(checkpoints)
	rebuilt := j.rebuildLocked()
	if j.projected != nil {
		res.Rebuilt = true
		if !sameFiles(rebuilt, j.projected) {
			add(len(frames)-1, IssueRebuild, "reconstructed world differs from the projected state")
		}
	}
	return res
}

func OpenJournal(path string) (*Journal, error) {
	j := &Journal{path: path}
	if err := j.scan(); err != nil {
		return nil, err
	}
	return j, nil
}

func (j *Journal) Path() string { return j.path }

func (j *Journal) scan() error {
	file, err := os.Open(j.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for line := 1; scanner.Scan(); line++ {
		raw := scanner.Bytes()
		if len(raw) == 0 {
			continue
		}
		if err := j.index(raw); err != nil {
			return fmt.Errorf("%s:%d: %w", JournalFile, line, err)
		}
	}
	return scanner.Err()
}

func (j *Journal) index(raw []byte) error {
	var header recordHeader
	if err := json.Unmarshal(raw, &header); err != nil {
		return fmt.Errorf("%w: %v", ErrBadRecord, err)
	}
	if header.V != FormatVersion {
		return fmt.Errorf("%w: record v%d, this build reads v%d", ErrBadRecord, header.V, FormatVersion)
	}

	switch header.Kind {
	case KindSnapshot:
		var record SnapshotRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		j.snapshots = append(j.snapshots, record)
		j.applyFrame(record)
	case KindRun:
		var record RunRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		j.runs = append(j.runs, record)
	case KindGrant:
		var record Grant
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		j.grants = append(j.grants, record)
	case KindConclusion:
		var record ConclusionRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		j.conclusions = append(j.conclusions, record)
	case KindConfirm:
		var record ConfirmRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		j.confirms = append(j.confirms, record)
	case KindEmission:
		var record EmissionRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		j.emissions = append(j.emissions, record)
	default:
		return fmt.Errorf("%w: unknown kind %q", ErrBadRecord, header.Kind)
	}
	return nil
}

func isSnapshotRecord(r any) bool {
	_, ok := r.(SnapshotRecord)
	return ok
}

func (j *Journal) Append(record any) error {

	body, err := json.Marshal(record)
	if err != nil {
		return err
	}
	body = append(body, '\n')

	j.mu.Lock()
	file, err := os.OpenFile(j.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		j.mu.Unlock()
		return err
	}
	if _, err := file.Write(body); err != nil {
		file.Close()
		j.mu.Unlock()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		j.mu.Unlock()
		return err
	}
	if err := file.Close(); err != nil {
		j.mu.Unlock()
		return err
	}
	snap := isSnapshotRecord(record)
	if err := j.index(body); err != nil {
		j.mu.Unlock()
		return err
	}
	j.mu.Unlock()
	if snap && j.onCheckpoint != nil {
		j.onCheckpoint()
	}
	return nil
}

func (j *Journal) Snapshots() []SnapshotRecord {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]SnapshotRecord(nil), j.snapshots...)
}

func (j *Journal) Runs() []RunRecord {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]RunRecord(nil), j.runs...)
}

func (j *Journal) Conclusions() []ConclusionRecord {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]ConclusionRecord(nil), j.conclusions...)
}

func (j *Journal) Grants() []Grant {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]Grant(nil), j.grants...)
}

func (j *Journal) Confirms() []ConfirmRecord {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]ConfirmRecord(nil), j.confirms...)
}

func (j *Journal) Emissions() []EmissionRecord {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]EmissionRecord(nil), j.emissions...)
}

func (j *Journal) Snapshot(id string) (SnapshotRecord, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, record := range j.snapshots {
		if record.ID == id {
			return record, true
		}
	}
	return SnapshotRecord{}, false
}

func (j *Journal) LatestSnapshot() (SnapshotRecord, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if len(j.snapshots) == 0 {
		return SnapshotRecord{}, false
	}
	return j.snapshots[len(j.snapshots)-1], true
}

func (j *Journal) FactualRun(checkpoint string) (RunRecord, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	for i := len(j.runs) - 1; i >= 0; i-- {
		record := j.runs[i]
		if record.Checkpoint == checkpoint && record.Arm == ArmBaseline {
			return record, true
		}
	}
	return RunRecord{}, false
}

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".partial-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func writeJSONAtomic(path string, value any) error {
	body, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, append(body, '\n'))
}
