package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// A replay is a counterfactual that stays inside the system's own rules: one
// checkpoint, the instructions recorded after it, and at most one of them
// replaced. Neither arm is a special execution path — both are built from the
// checkpoint's files and run every sentence back through the door (`Admit`) and
// the executor, so a replay cannot do something the original history could not.
//
// Nothing is written to the recorded journal. The two arms get their own
// journals under a temporary directory; the object store is shared, because
// objects are content-addressed and immutable, so a replay can add a blob but
// can never change one the history already names.

// ErrReplay means the request cannot be answered as stated: an unknown
// checkpoint, no recorded steps, or a swap outside the replay. Nothing ran.
var ErrReplay = fmt.Errorf("replay_refused")

type ReplaySwap struct {
	// At is the zero-based step inside the replay whose sentence is replaced.
	At int `json:"at"`
	// Instruction is what should have been sent instead. It goes through the
	// same door as everything else, so an illegal replacement is refused before
	// either arm runs.
	Instruction string `json:"instruction"`
}

type ReplayRequest struct {
	Checkpoint string      `json:"checkpoint"`
	Steps      int         `json:"steps"`
	Swap       *ReplaySwap `json:"swap"`
}

// ReplayStep is one sentence and what it did in each arm. Same is the measured
// answer to "did the swap change anything by this point?", not a claim about
// intent: the module's state digest is compared after every step.
type ReplayStep struct {
	Index       int    `json:"index"`
	Instruction string `json:"instruction"`
	Swapped     bool   `json:"swapped"`
	Effect      string `json:"effect"`
	Code        string `json:"code,omitempty"`
	Same        bool   `json:"same"`
}

type ReplayReport struct {
	Checkpoint string `json:"checkpoint"`
	// Complete is true when the replay covered every instruction recorded after
	// the checkpoint, which is the only case where Reproduced can mean anything.
	Complete bool `json:"complete"`
	// Reproduced is true when the unswapped arm ended at the state the journal
	// actually holds. A replay that cannot reproduce history cannot attribute a
	// difference to anything.
	Reproduced      bool         `json:"reproduced"`
	Diverged        bool         `json:"diverged"`
	FirstDivergence int          `json:"first_divergence"`
	Steps           []ReplayStep `json:"steps"`
	Diff            []DiffRow    `json:"diff,omitempty"`
	// The comparison is by module state digest, not by inspecting keys: with one
	// module the numbers line up with the file table, and with two they would
	// still mean "these two runs are at the same state".
	Module         string `json:"module,omitempty"`
	BaselineDigest string `json:"baseline_digest,omitempty"`
	VariantDigest  string `json:"variant_digest,omitempty"`
	RecordedDigest string `json:"recorded_digest,omitempty"`
}

func (s *Server) runReplay(request ReplayRequest) (ReplayReport, error) {
	checkpoint, files, ok := s.checkpointFiles(request.Checkpoint)
	if !ok {
		return ReplayReport{}, fmt.Errorf("%w: no snapshot %q", ErrReplay, request.Checkpoint)
	}
	recorded, complete, err := s.replayPlan(checkpoint, request)
	if err != nil {
		return ReplayReport{}, err
	}

	baseline, closeBaseline, err := s.newReplayArm(checkpoint, files)
	if err != nil {
		return ReplayReport{}, err
	}
	defer closeBaseline()
	variant, closeVariant, err := s.newReplayArm(checkpoint, files)
	if err != nil {
		return ReplayReport{}, err
	}
	defer closeVariant()

	report := ReplayReport{
		Checkpoint:      checkpoint.ID,
		Complete:        complete,
		FirstDivergence: -1,
		Steps:           make([]ReplayStep, 0, len(recorded)),
	}
	for i, command := range recorded {
		step, err := replayStep(baseline, variant, i, command, request.Swap)
		if err != nil {
			return ReplayReport{}, err
		}
		if !step.Same && report.FirstDivergence < 0 {
			report.FirstDivergence = i
		}
		report.Diverged = report.Diverged || !step.Same
		report.Steps = append(report.Steps, step)
	}
	return s.finishReplay(report, baseline, variant)
}

// replayPlan settles how much of the history is under test and whether the
// replacement is legal, before either arm is built. The replacement is text like
// any other: refusing it here is what keeps a bad swap from leaving half a
// counterfactual behind.
func (s *Server) replayPlan(checkpoint SnapshotRecord, request ReplayRequest) ([]CommandRecord, bool, error) {
	recorded := s.commandsAfter(checkpoint)
	if len(recorded) == 0 {
		return nil, false, fmt.Errorf("%w: nothing recorded after checkpoint %s", ErrReplay, ShortID(checkpoint.ID))
	}
	complete := true
	if request.Steps > 0 && request.Steps < len(recorded) {
		recorded = recorded[:request.Steps]
		complete = false
	}
	if request.Steps < 0 || request.Steps > len(recorded) {
		return nil, false, fmt.Errorf("%w: %d steps asked for, %d recorded", ErrReplay, request.Steps, len(recorded))
	}
	if request.Swap == nil {
		return recorded, complete, nil
	}
	if request.Swap.At < 0 || request.Swap.At >= len(recorded) {
		return nil, false, fmt.Errorf("%w: swap step %d is outside 0..%d", ErrReplay, request.Swap.At, len(recorded)-1)
	}
	if request.Swap.Instruction == "" {
		return nil, false, fmt.Errorf("%w: a swap needs replacement text", ErrReplay)
	}
	if _, err := s.Admit(request.Swap.Instruction); err != nil {
		return nil, false, fmt.Errorf("%w: swap step %d: %v", ErrReplay, request.Swap.At, err)
	}
	return recorded, complete, nil
}

// replayStep runs one sentence in both arms and reports what the variant did.
// Both calls go through runInstructionOnActor, which is the door plus the
// executor: a replay has no second way in.
func replayStep(baseline, variant *Server, i int, command CommandRecord, swap *ReplaySwap) (ReplayStep, error) {
	variantText := command.Instruction
	swapped := swap != nil && swap.At == i
	if swapped {
		variantText = swap.Instruction
	}
	if _, err := baseline.runInstructionOnActor(command.Instruction, "replay"); err != nil {
		return ReplayStep{}, fmt.Errorf("%w: recorded step %d no longer admits: %v", ErrReplay, i, err)
	}
	out, err := variant.runInstructionOnActor(variantText, "replay")
	if err != nil {
		return ReplayStep{}, fmt.Errorf("%w: step %d: %v", ErrReplay, i, err)
	}
	baseDigest, err := baseline.World.Digest()
	if err != nil {
		return ReplayStep{}, err
	}
	variantDigest, err := variant.World.Digest()
	if err != nil {
		return ReplayStep{}, err
	}
	return ReplayStep{
		Index:       i,
		Instruction: variantText,
		Swapped:     swapped,
		Effect:      out.Effect,
		Code:        out.Code,
		Same:        baseDigest == variantDigest,
	}, nil
}

// finishReplay compares the arms' final states and, when the whole recorded tail
// was replayed, checks the unswapped arm against the state the journal holds. The
// answer is a digest comparison; the diff is only there for a person who wants to
// see which keys moved.
func (s *Server) finishReplay(report ReplayReport, baseline, variant *Server) (ReplayReport, error) {
	module := s.module()
	baseDigest, err := baseline.World.Digest()
	if err != nil {
		return ReplayReport{}, err
	}
	variantDigest, err := variant.World.Digest()
	if err != nil {
		return ReplayReport{}, err
	}
	recordedDigest, err := module.Digest(s.Journal.Projected())
	if err != nil {
		return ReplayReport{}, err
	}
	report.Module = module.Name()
	report.BaselineDigest = baseDigest
	report.VariantDigest = variantDigest
	report.RecordedDigest = recordedDigest
	if report.Complete {
		report.Reproduced = baseDigest == recordedDigest
	}

	baseWorld, err := baseline.World.Current()
	if err != nil {
		return ReplayReport{}, err
	}
	variantWorld, err := variant.World.Current()
	if err != nil {
		return ReplayReport{}, err
	}
	report.Diff = stateDiff(s.Store, baseWorld, variantWorld)
	return report, nil
}

// checkpointFiles is the projected world at a snapshot, whether that frame stored
// its files in full (seed, checkpoint) or as a diff.
func (s *Server) checkpointFiles(id string) (SnapshotRecord, map[string]string, bool) {
	records := s.Journal.Snapshots()
	files := s.Journal.FrameFilesAll()
	for i, record := range records {
		if record.ID == id {
			return record, files[i], true
		}
	}
	return SnapshotRecord{}, nil, false
}

// commandsAfter lists the instructions that entered after a snapshot, in journal
// order. Sequence numbers are the authority on order, and a command's seq is
// comparable with a frame's seq because both come from one journal.
func (s *Server) commandsAfter(snapshot SnapshotRecord) []CommandRecord {
	var out []CommandRecord
	for _, command := range s.Journal.Commands() {
		if command.Seq > snapshot.Seq {
			out = append(out, command)
		}
	}
	return out
}

// newReplayArm builds an isolated server that starts at the checkpoint's world.
// It shares the object store and the registry (read-only), and owns its journal
// and projection, so nothing it does can reach the recorded history.
func (s *Server) newReplayArm(checkpoint SnapshotRecord, files map[string]string) (*Server, func(), error) {
	dir, err := os.MkdirTemp("", "reassay-replay-")
	if err != nil {
		return nil, nil, fmt.Errorf("%w: scratch state: %v", ErrReplay, err)
	}
	cleanup := func() { _ = os.RemoveAll(dir) }

	journal, err := OpenJournal(filepath.Join(dir, JournalFile))
	if err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("%w: scratch journal: %v", ErrReplay, err)
	}
	arm := &Server{
		Store:    s.Store,
		Journal:  journal,
		World:    &World{Store: s.Store, Mod: fsDefault, Files: copyFiles(files)},
		Now:      s.Now,
		Registry: s.Registry,
		Settings: s.Settings,
		Retry:    s.Retry,
		Clock:    &HLC{},
	}
	// The checkpoint's identity is kept (its files are the same), but its time is
	// not: this replay happens now, and a grant issued since the original run is
	// part of the present whether or not it existed then.
	err = journal.Append(SnapshotRecord{
		V: FormatVersion, Kind: KindSnapshot,
		ID: checkpoint.ID, Parent: "",
		At: s.Now(), Origin: "replay",
		Files: copyFiles(files),
	})
	if err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("%w: scratch seed: %v", ErrReplay, err)
	}
	for _, grant := range s.Journal.Grants() {
		if err := journal.Append(grant); err != nil {
			cleanup()
			return nil, nil, fmt.Errorf("%w: scratch grant: %v", ErrReplay, err)
		}
	}
	return arm, cleanup, nil
}

// stateDiff is the final comparison: one row per key the two arms disagree on.
// Body previews come from the shared store, so a row shows the bytes a person
// would read rather than two hashes they cannot.
func stateDiff(store *Store, baseline, variant map[string]string) []DiffRow {
	keys := make(map[string]bool, len(baseline)+len(variant))
	for key := range baseline {
		keys[key] = true
	}
	for key := range variant {
		keys[key] = true
	}
	ordered := make([]string, 0, len(keys))
	for key := range keys {
		ordered = append(ordered, key)
	}
	sort.Strings(ordered)

	rows := make([]DiffRow, 0, len(ordered))
	for _, key := range ordered {
		left, right := baseline[key], variant[key]
		if left == right {
			continue
		}
		rows = append(rows, DiffRow{
			Key: key, Baseline: left, Variant: right,
			BaselineText: preview(store, left),
			VariantText:  preview(store, right),
		})
	}
	return rows
}
