package main

import (
	"bufio"
	"bytes"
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

	"github.com/klauspost/compress/zstd"
)

const FormatVersion = 3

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
	ErrUnknownVar  = errors.New("unknown_variant")
	ErrNoImport    = errors.New("no_import_source")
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

// zstdMagic is the standard zstd frame magic (little-endian 0xFD2FB528).
var zstdMagic = []byte{0x28, 0xb5, 0x2f, 0xfd}

// Put stores plaintext under the sha256 of the uncompressed bytes. On disk the
// payload is a zstd frame so the object store stays small; the id never changes
// when compression settings change, so digests and frames stay comparable.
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
	encoded, err := encodeObject(b)
	if err != nil {
		return "", err
	}
	if err := writeFileAtomic(path, encoded); err != nil {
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
	raw, err := os.ReadFile(s.ObjectPath(id))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", ErrNoBlob, id)
	}
	if err != nil {
		return nil, err
	}
	plain, err := decodeObject(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrCorrupt, id, err)
	}
	sum := sha256.Sum256(plain)
	if got := hex.EncodeToString(sum[:]); got != id {
		return nil, fmt.Errorf("%w: %s hashes to %s", ErrCorrupt, id, got)
	}
	return plain, nil
}

func (s *Store) Has(id string) bool {
	if !validBlobID(id) {
		return false
	}
	_, err := os.Stat(s.ObjectPath(id))
	return err == nil
}

func encodeObject(plain []byte) ([]byte, error) {
	enc, err := zstd.NewWriter(nil)
	if err != nil {
		return nil, err
	}
	defer enc.Close()
	return enc.EncodeAll(plain, make([]byte, 0, len(plain)/2)), nil
}

// decodeObject returns plaintext. New objects are zstd frames; pre-compression
// libraries stored raw bytes whose sha256 is the id — those still load.
func decodeObject(raw []byte) ([]byte, error) {
	if len(raw) >= 4 && bytes.Equal(raw[:4], zstdMagic) {
		dec, err := zstd.NewReader(nil)
		if err != nil {
			return nil, err
		}
		defer dec.Close()
		return dec.DecodeAll(raw, nil)
	}
	return raw, nil
}

type recordHeader struct {
	V    int    `json:"v"`
	Kind string `json:"kind"`
	Seq  uint64 `json:"seq"`
	Prev string `json:"prev"`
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
	Seq         uint64            `json:"seq,omitempty"`
	Prev        string            `json:"prev,omitempty"`
	ID          string            `json:"id"`
	Parent      string            `json:"parent"`
	At          int64             `json:"at"`
	Origin      string            `json:"origin"`
	Instruction string            `json:"instruction,omitempty"`
	CallID      string            `json:"call_id,omitempty"`
	BackwardCmd string            `json:"backward_cmd,omitempty"`
	Files       map[string]string `json:"files,omitempty"`
	Forward     []Change          `json:"forward,omitempty"`
	Backward    []Change          `json:"backward,omitempty"`
}

type RunRecord struct {
	V           int           `json:"v"`
	Kind        string        `json:"kind"`
	Seq         uint64        `json:"seq,omitempty"`
	Prev        string        `json:"prev,omitempty"`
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
	Seq        uint64     `json:"seq,omitempty"`
	Prev       string     `json:"prev,omitempty"`
	RunID      string     `json:"run_id"`
	Conclusion Conclusion `json:"conclusion"`
	At         int64      `json:"at"`
}

type ConfirmRecord struct {
	V        int    `json:"v"`
	Kind     string `json:"kind"`
	Seq      uint64 `json:"seq,omitempty"`
	Prev     string `json:"prev,omitempty"`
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
	Seq      uint64 `json:"seq,omitempty"`
	Prev     string `json:"prev,omitempty"`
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

// RegisterRecord is a Registration change that entered history. The user table
// is rebuilt from these on open so registry.json is a cache, not the authority.
type RegisterRecord struct {
	V          int      `json:"v"`
	Kind       string   `json:"kind"`
	Seq        uint64   `json:"seq,omitempty"`
	Prev       string   `json:"prev,omitempty"`
	Action     string   `json:"action"` // register | tombstone | supersede
	Manifest   Manifest `json:"manifest"`
	Supersedes string   `json:"supersedes,omitempty"`
	At         int64    `json:"at"`
}

// CallRecord is one event in the life of one call: an attempt started, an
// attempt did not happen, or the call reached a conclusion. Every record of a
// call carries the same CallID, so the trace is a filter, not a join.
//
// The event set is closed and small — see the Effect constants. A record is
// written when an attempt is authorized, when that attempt does not happen, and
// when the call concludes; nothing is ever rewritten.
type CallRecord struct {
	V       int    `json:"v"`
	Kind    string `json:"kind"`
	Seq     uint64 `json:"seq,omitempty"`
	Prev    string `json:"prev,omitempty"`
	CallID  string `json:"call_id"`
	Run     string `json:"run,omitempty"`
	Step    int    `json:"step,omitempty"`
	Attempt int    `json:"attempt,omitempty"`
	// TraceID and ParentID place the call in a causal tree. A root call is its
	// own trace and has no parent; a composed step names the composite's call as
	// its parent. Nothing in this build nests yet, but the shape is recorded so a
	// trace never has to be retro-fitted onto history.
	TraceID    string `json:"trace_id,omitempty"`
	ParentID   string `json:"parent_id,omitempty"`
	User       string `json:"user_id"`
	Capability string `json:"capability"`
	Manifest   string `json:"manifest"`
	// AuthRef is the formal identity of an external entity, copied from the
	// registration. Internal calls leave it empty.
	AuthRef string   `json:"auth_ref,omitempty"`
	Paths   []string `json:"paths,omitempty"`
	Effect  string   `json:"effect"`
	RuleID  string   `json:"rule_id"`
	GrantID string   `json:"grant_id,omitempty"`
	// Code is the failure class: one token from the closed table in retry.go.
	// A denial records its denial class here too, so "why" is a type in the log
	// and Detail is prose beside it.
	Code   string `json:"code,omitempty"`
	Detail string `json:"detail,omitempty"`
	At     int64  `json:"at"`
}

// Succeeded reports whether this record concludes a call that finished.
func (c CallRecord) Succeeded() bool { return c.Effect == EffectOK }

// Terminal reports whether this record closes the call, so no further record
// for the same CallID is expected.
func (c CallRecord) Terminal() bool {
	return c.Effect == EffectOK || c.Effect == EffectDeny || c.Effect == EffectClosed
}

// CommandRecord is the instruction as it entered the executor, before anything
// was resolved or authorized. It is the inbound half of a call: what was asked,
// by whom, with which arguments, and when. The caller's own words are kept
// verbatim because they are the only description of the gesture that the
// requester actually chose.
type CommandRecord struct {
	V           int               `json:"v"`
	Kind        string            `json:"kind"`
	Seq         uint64            `json:"seq,omitempty"`
	Prev        string            `json:"prev,omitempty"`
	CallID      string            `json:"call_id"`
	Run         string            `json:"run,omitempty"`
	Step        int               `json:"step,omitempty"`
	TraceID     string            `json:"trace_id,omitempty"`
	ParentID    string            `json:"parent_id,omitempty"`
	User        string            `json:"user_id"`
	Capability  string            `json:"capability"`
	Manifest    string            `json:"manifest"`
	Origin      string            `json:"origin,omitempty"`
	Instruction string            `json:"instruction,omitempty"`
	Args        []string          `json:"args,omitempty"`
	Meta        map[string]string `json:"meta,omitempty"`
	Paths       []string          `json:"paths,omitempty"`
	// Base is the world the instruction was computed against, when the caller
	// supplied one. Recording it makes the precondition part of the message
	// rather than a check the UI happened to perform.
	Base string `json:"base,omitempty"`
	At   int64  `json:"at"`
}

const (
	KindSnapshot   = "snapshot"
	KindRun        = "run"
	KindGrant      = "grant"
	KindConclusion = "conclusion"
	KindConfirm    = "confirm"
	KindEmission   = "emission"
	KindRegister   = "register"
	KindCommand    = "command"
	KindCall       = "call"
)

// The life of one call, as records that share a CallID:
//
//	command   the instruction entered the executor              (once per call)
//	call permit  that attempt passed authorization and started
//	call fail    that attempt did not happen: the capability refused it,
//	             faulted, or could not express its inverse
//	call ok      the call finished; a Frame names the world change, if any
//	call deny    authorization refused the attempt            (terminal)
//	call closed  the retry loop stopped on the last failure    (terminal)
//
// deny, ok and closed are terminal; permit and fail are not. So the last record
// for a CallID is the call's conclusion, and a last record of permit or fail
// says the call was interrupted — which is exactly what a crash between records
// is, and it should be visible rather than inferred.
const (
	EffectPermit = "permit"
	EffectDeny   = "deny"
	EffectFail   = "fail"
	EffectOK     = "ok"
	EffectClosed = "closed"
)

const (
	RuleGrantMatch  = "grant.match"
	RuleNoManifest  = "manifest.unavailable"
	RuleDefaultDeny = "default.deny"
)

type Journal struct {
	path string
	mu   sync.Mutex

	nextSeq  uint64
	lastHash string

	snapshots   []SnapshotRecord
	runs        []RunRecord
	grants      []Grant
	conclusions []ConclusionRecord
	confirms    []ConfirmRecord
	emissions   []EmissionRecord
	registers   []RegisterRecord
	commands    []CommandRecord
	calls       []CallRecord

	// lastID is the most recent message id the log issued. It seeds the hybrid
	// clock at open, so a restart cannot reissue a name history already holds.
	lastID string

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
	// IssueOrphanFrame means a frame names a call the pool does not have. The
	// frames are an index over the instruction pool, so a frame the pool cannot
	// explain is a change nobody asked for.
	IssueOrphanFrame = "frame_without_instruction"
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

// verifyIssues is the append list each stage writes into, so a stage reads as the
// question it asks rather than as slice plumbing.
type verifyIssues []VerifyIssue

func (v *verifyIssues) add(frame int, code, detail string) {
	*v = append(*v, VerifyIssue{Frame: frame, Code: code, Detail: detail})
}

// Verify walks the log and reports what does not add up.
//
// It asks five separate questions, and they are separate functions because a
// later answer is only meaningful if the earlier one held: is the chain the chain
// (verifyChain), does every frame name something that was asked for
// (verifyRequested), is the inverse the exact inverse (verifyInverse), do the
// forward columns and checkpoints agree with the world they describe
// (verifyFrames), and does replaying backwards land where the frames say it
// should (verifyReplay).
func (j *Journal) Verify(corePaths []string) VerifyResult {
	j.mu.Lock()
	defer j.mu.Unlock()
	frames := j.snapshots
	res := VerifyResult{Frames: len(frames), CorePaths: append([]string{}, corePaths...)}
	if len(frames) == 0 {
		return res
	}
	res.Issues = append(res.Issues, verifyChain(frames)...)
	res.Issues = append(res.Issues, j.verifyRequested(frames)...)
	res.Issues = append(res.Issues, verifyInverse(frames)...)
	forward, checkpoints, issues := verifyFrames(frames, corePaths)
	res.Issues = append(res.Issues, issues...)
	res.Issues = append(res.Issues, verifyReplay(frames, forward, checkpoints)...)
	res.Anchors = len(checkpoints)
	if j.projected != nil {
		res.Rebuilt = true
		if rebuilt := j.rebuildLocked(); !sameFiles(rebuilt, j.projected) {
			res.Issues = append(res.Issues, VerifyIssue{
				Frame: len(frames) - 1, Code: IssueRebuild,
				Detail: "reconstructed world differs from the projected state",
			})
		}
	}
	return res
}

// verifyChain: a frame's id must commit to its own content, and its parent must be
// the frame before it. This is the only stage that looks at nothing but the frames.
func verifyChain(frames []SnapshotRecord) []VerifyIssue {
	var issues verifyIssues
	for i, f := range frames {
		if want := frameCommitment(f); f.ID != want {
			issues.add(i, IssueCommitment,
				fmt.Sprintf("id %s, content commits to %s", ShortID(f.ID), ShortID(want)))
		}
		if i > 0 && f.Parent != frames[i-1].ID {
			issues.add(i, IssueParent,
				fmt.Sprintf("parent %s, previous %s", ShortID(f.Parent), ShortID(frames[i-1].ID)))
		}
	}
	return issues
}

// verifyRequested: the frames are an index over the instruction pool, so a diff
// frame has to name a call the pool holds. A change nobody asked for is not
// evidence of anything.
func (j *Journal) verifyRequested(frames []SnapshotRecord) []VerifyIssue {
	known := make(map[string]bool, len(j.commands)+len(j.calls))
	for _, command := range j.commands {
		known[command.CallID] = true
	}
	for _, call := range j.calls {
		known[call.CallID] = true
	}
	var issues verifyIssues
	for i, f := range frames {
		if f.Files == nil && f.CallID != "" && !known[f.CallID] {
			issues.add(i, IssueOrphanFrame,
				fmt.Sprintf("frame names call %s, which is not in the instruction pool", f.CallID))
		}
	}
	return issues
}

// verifyInverse: the backward column must be the exact inverse of the forward
// column, position by position. It needs no world, so it is its own pass.
func verifyInverse(frames []SnapshotRecord) []VerifyIssue {
	var issues verifyIssues
	for i, f := range frames {
		if len(f.Backward) != len(f.Forward) {
			issues.add(i, IssueInverse,
				fmt.Sprintf("forward %d changes, backward %d", len(f.Forward), len(f.Backward)))
			continue
		}
		for k, ch := range f.Backward {
			if ch != f.Forward[k].Invert() {
				issues.add(i, IssueInverse, fmt.Sprintf("change %d on %s", k, ch.Path))
				break
			}
		}
	}
	return issues
}

// verifyFrames accumulates the world the frames describe and checks each frame
// against it: nothing under corePaths may move, and each Before must be the value
// that was actually there. A checkpoint is held to the same world, and it may not
// carry delta columns — replay would discard them, so accepting one would mean
// accepting two different histories.
func verifyFrames(frames []SnapshotRecord, corePaths []string) ([]map[string]string, []int, []VerifyIssue) {
	var issues verifyIssues
	forward := make([]map[string]string, len(frames))
	checkpoints := make([]int, 0, 4)
	cur := map[string]string{}
	for i, f := range frames {
		for _, ch := range f.Forward {
			if protectedPath(ch.Path, corePaths) {
				issues.add(i, IssueCoreCode, ch.Path)
			}
			if cur[ch.Path] != ch.Before {
				issues.add(i, IssueBefore, ch.Path)
			}
		}
		if f.Files == nil {
			for _, ch := range f.Forward {
				applyChange(cur, ch)
			}
		} else {
			checkpoints = append(checkpoints, i)
			if i > 0 && !sameFiles(cur, f.Files) {
				issues.add(i, IssueAnchor, "checkpoint files differ from the world rebuilt from forward deltas")
			}
			if len(f.Forward) > 0 || len(f.Backward) > 0 {
				issues.add(i, IssueCheckpointConflict, "checkpoint frame carries delta columns that replay would discard")
			}
			cur = copyFiles(f.Files)
		}
		forward[i] = copyFiles(cur)
	}
	return forward, checkpoints, issues
}

// verifyReplay walks each segment between checkpoints backwards: applying a
// frame's backward column has to return the state before that frame. Segments stop
// at checkpoints because those are where the forward accumulation was pinned.
func verifyReplay(frames []SnapshotRecord, forward []map[string]string, checkpoints []int) []VerifyIssue {
	var issues verifyIssues
	segment := func(from, to int) {
		back := copyFiles(forward[to])
		for i := to; i >= from; i-- {
			if !sameFiles(back, forward[i]) {
				issues.add(i, IssueReplay, "backward replay disagrees with forward accumulation")
			}
			for _, ch := range frames[i].Backward {
				applyChange(back, ch)
			}
		}
	}
	start := 0
	for _, c := range checkpoints {
		if c > start {
			segment(start, c-1)
		}
		start = c
	}
	segment(start, len(frames)-1)
	return issues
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
	if header.Seq != j.nextSeq+1 {
		return fmt.Errorf("%w: seq %d, want %d", ErrBadRecord, header.Seq, j.nextSeq+1)
	}
	if header.Prev != j.lastHash {
		return fmt.Errorf("%w: prev %s, want %s", ErrBadRecord, ShortID(header.Prev), ShortID(j.lastHash))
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
	case KindRegister:
		var record RegisterRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		j.registers = append(j.registers, record)
	case KindCommand:
		var record CommandRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		j.commands = append(j.commands, record)
	case KindCall:
		var record CallRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		j.calls = append(j.calls, record)
		j.lastID = record.CallID
	default:
		return fmt.Errorf("%w: unknown kind %q", ErrBadRecord, header.Kind)
	}
	j.nextSeq = header.Seq
	j.lastHash = lineHash(raw)
	return nil
}

func lineHash(raw []byte) string {
	sum := sha256.Sum256(bytes.TrimSuffix(raw, []byte("\n")))
	return hex.EncodeToString(sum[:])
}

func stampRecord(body []byte, seq uint64, prev string) ([]byte, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadRecord, err)
	}
	encodedSeq, _ := json.Marshal(seq)
	encodedPrev, _ := json.Marshal(prev)
	fields["seq"] = encodedSeq
	fields["prev"] = encodedPrev
	return json.Marshal(fields)
}

func (j *Journal) Append(record any) error {
	body, err := json.Marshal(record)
	if err != nil {
		return err
	}

	j.mu.Lock()
	defer j.mu.Unlock()

	stamped, err := stampRecord(body, j.nextSeq+1, j.lastHash)
	if err != nil {
		return err
	}
	line := append(stamped, '\n')

	file, err := os.OpenFile(j.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := file.Write(line); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return j.index(stamped)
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

func (j *Journal) Registers() []RegisterRecord {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]RegisterRecord(nil), j.registers...)
}

func (j *Journal) Calls() []CallRecord {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]CallRecord(nil), j.calls...)
}

// LastMessageID is the most recent id the log issued.
func (j *Journal) LastMessageID() string {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.lastID
}

// Commands is every instruction that entered the executor, in arrival order.
func (j *Journal) Commands() []CommandRecord {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]CommandRecord(nil), j.commands...)
}

// PoolEntry is one instruction and what became of it. The pool is the primary
// structure of the journal: every instruction that was offered, in order, with
// its attempts and its conclusion. Frames are an index over this for time
// travel, not a second history.
type PoolEntry struct {
	CallID string
	// Command is nil for a call recorded before instructions were captured, so
	// an old journal reads as "this happened, and what was asked is not known"
	// rather than pretending the call had no request.
	Command  *CommandRecord
	Attempts []CallRecord
	Effect   string
	Code     string
	Frame    string
	// State is the delivery state: queued, in flight, or settled. It is derived
	// from Attempts, never stored (see broker.go).
	State DeliveryState
}

// Pool folds the journal into one entry per instruction.
func (j *Journal) Pool() []PoolEntry {
	j.mu.Lock()
	defer j.mu.Unlock()

	frames := make(map[string]string, len(j.snapshots))
	for _, frame := range j.snapshots {
		if frame.CallID != "" {
			frames[frame.CallID] = frame.ID
		}
	}

	at := make(map[string]int, len(j.commands)+len(j.calls))
	out := make([]PoolEntry, 0, len(j.commands))
	for _, command := range j.commands {
		record := command
		at[command.CallID] = len(out)
		out = append(out, PoolEntry{CallID: command.CallID, Command: &record})
	}
	for _, call := range j.calls {
		i, seen := at[call.CallID]
		if !seen {
			// A call with no command: an older journal, or a frame written
			// before the pool existed. Keep it, marked as unexplained.
			at[call.CallID] = len(out)
			out = append(out, PoolEntry{CallID: call.CallID})
			i = at[call.CallID]
		}
		entry := &out[i]
		entry.Attempts = append(entry.Attempts, call)
		entry.Effect = call.Effect
		entry.Code = call.Code
	}
	for i := range out {
		out[i].Frame = frames[out[i].CallID]
		out[i].State = deliveryState(out[i].Attempts)
	}
	return out
}

// EffectiveCalls folds the call log to one record per call id, keeping the last.
// A call that was permitted and then failed has two records; folding turns them
// into the failure, which is what actually happened. Order follows the first
// sighting, so the result is stable across restarts.
func (j *Journal) EffectiveCalls() []CallRecord {
	j.mu.Lock()
	defer j.mu.Unlock()
	at := make(map[string]int, len(j.calls))
	out := make([]CallRecord, 0, len(j.calls))
	for _, call := range j.calls {
		if i, seen := at[call.CallID]; seen {
			out[i] = call
			continue
		}
		at[call.CallID] = len(out)
		out = append(out, call)
	}
	return out
}

// CommittedCalls is the set of call ids that a frame names: those calls moved
// the world. It is derived from the frames rather than stored, so it cannot
// disagree with them.
func (j *Journal) CommittedCalls() map[string]bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make(map[string]bool, len(j.snapshots))
	for _, frame := range j.snapshots {
		if frame.CallID != "" {
			out[frame.CallID] = true
		}
	}
	return out
}

// Tombstones reports, for every path currently absent, the blob its deletion
// kept in history. It is derived by folding the frames, never stored: a stored
// tombstone table could disagree with the frames that produced it.
func (j *Journal) Tombstones() map[string]string {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := map[string]string{}
	for _, frame := range j.snapshots {
		if frame.Files != nil {
			continue
		}
		for _, change := range frame.Forward {
			if change.After == "" {
				if change.Before != "" {
					out[change.Path] = change.Before
				}
				continue
			}
			delete(out, change.Path)
		}
	}
	for path := range j.projected {
		delete(out, path)
	}
	return out
}

// NextSeq reports the seq the next appended record will receive. Callers use it
// to mint an id before appending, so ids stay clock-free and collision-free.
func (j *Journal) NextSeq() uint64 {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.nextSeq + 1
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
