package filesystem

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/id"
)

type Eligibility struct {
	Eligible bool   `json:"eligible"`
	Reason   string `json:"reason"`
}

func UndoEligible(result TxResult, now time.Time) Eligibility {
	if result.ID == "" {
		return Eligibility{Reason: "not_found"}
	}
	if result.UndoOf != "" {
		return Eligibility{Reason: "undo operations cannot be undone"}
	}
	if result.UndoneBy != "" {
		return Eligibility{Reason: "already undone"}
	}
	if result.Status != StatusSucceeded {
		return Eligibility{Reason: "operation did not commit"}
	}
	if len(result.Stages) == 0 {
		return Eligibility{Reason: "no reversible effects"}
	}
	for _, stage := range result.Stages {
		for _, atom := range stage.Atoms {
			if atom.Status != StatusSucceeded {
				continue
			}
			if atom.Inverse == nil {
				return Eligibility{Reason: "inverse witness is unavailable"}
			}
			if atom.Inverse.Kind == AtomKindRestoreQuarantine && atom.Inverse.ExpiresAtMS > 0 && now.UnixMilli() > atom.Inverse.ExpiresAtMS {
				return Eligibility{Reason: "quarantine expired"}
			}
		}
	}
	return Eligibility{Eligible: true, Reason: "eligible"}
}

func PreflightUndoGroup(root *os.Root, dataDir string, originals []TxResult) error {
	engine, err := OpenEngine(root, dataDir)
	if err != nil {
		return err
	}
	validatedPaths := make(map[string]bool)
	for originalIndex := len(originals) - 1; originalIndex >= 0; originalIndex-- {
		original := originals[originalIndex]
		if !UndoEligible(original, time.Now()).Eligible {
			return ErrConflict
		}
		for stageIndex := len(original.Stages) - 1; stageIndex >= 0; stageIndex-- {
			stage := original.Stages[stageIndex]
			for atomIndex := len(stage.Atoms) - 1; atomIndex >= 0; atomIndex-- {
				atom := stage.Atoms[atomIndex]
				if atom.Status != StatusSucceeded || atom.Inverse == nil {
					continue
				}
				if validatedPaths[atom.Inverse.After.Path] {
					if atom.Inverse.Kind == AtomKindRestoreQuarantine {
						if err := engine.verifyQuarantine(atom.Inverse); err != nil {
							return err
						}
					}
					continue
				}
				if err := engine.preflightInverse(atom); err != nil {
					return err
				}
				validatedPaths[atom.Inverse.After.Path] = true
			}
		}
	}
	return nil
}

func (e *Engine) Undo(ctx context.Context, original TxResult) (TxResult, error) {
	if err := ctx.Err(); err != nil {
		return TxResult{}, err
	}
	eligibility := UndoEligible(original, time.Now())
	if !eligibility.Eligible {
		return TxResult{}, ErrConflict
	}
	e.cwd = "."
	e.readSet = make(map[string]PathState)
	e.mutated = make(map[string]bool)
	atoms := make([]Atom, 0)
	stages := make([]Stage, len(original.Stages))
	for stageIndex := range original.Stages {
		stages[stageIndex] = Stage{Index: stageIndex, Raw: original.Stages[stageIndex].Raw, Command: original.Stages[stageIndex].Command, Status: StatusPending, Atoms: make([]Atom, 0, len(original.Stages[stageIndex].Atoms))}
		for atomIndex := range original.Stages[stageIndex].Atoms {
			forward := original.Stages[stageIndex].Atoms[atomIndex]
			if forward.Status != StatusSucceeded || forward.Inverse == nil {
				continue
			}
			inverseID, err := id.New("atm")
			if err != nil {
				return TxResult{}, err
			}
			inverse := Atom{ID: inverseID, Kind: forward.Inverse.Kind, StageIndex: stageIndex, Paths: append([]string(nil), forward.Paths...), Status: StatusPending, Inverse: forward.Inverse}
			atoms = append(atoms, inverse)
		}
	}
	for index := len(atoms) - 1; index >= 0; index-- {
		if err := e.preflightInverse(atoms[index]); err != nil {
			return TxResult{}, err
		}
	}
	undoID, err := id.New("op")
	if err != nil {
		return TxResult{}, err
	}
	result := TxResult{ID: undoID, Decision: access.Decision{Outcome: access.OutcomeApplied}, Status: StatusRunning, StartedAt: e.clock.Now(), Stages: stages, UndoOf: original.ID, VerifyAfter: true}
	for index := len(atoms) - 1; index >= 0; index-- {
		atom := atoms[index]
		started := e.clock.Now()
		atom.StartedAt = &started
		atom.Status = StatusRunning
		if err := e.inverseAtom(atom); err != nil {
			atom.Status = StatusFailed
			atom.Failure = failurePointer(failureFor(err))
			result.Stages[atom.StageIndex].Atoms = append(result.Stages[atom.StageIndex].Atoms, atom)
			result.Status = StatusUnresolved
			result.Decision = access.Decision{Outcome: access.OutcomeHaltedByConflict, ReasonCode: failureFor(err).Code}
			finished := e.clock.Now()
			result.FinishedAt = &finished
			return result, err
		}
		atom.Status = StatusSucceeded
		finished := e.clock.Now()
		atom.FinishedAt = &finished
		result.Stages[atom.StageIndex].Atoms = append(result.Stages[atom.StageIndex].Atoms, atom)
	}
	for stageIndex := range result.Stages {
		if len(result.Stages[stageIndex].Atoms) == 0 {
			result.Stages[stageIndex].Status = StatusSkipped
		} else {
			result.Stages[stageIndex].Status = StatusSucceeded
		}
	}
	result.Status = StatusSucceeded
	finished := e.clock.Now()
	result.FinishedAt = &finished
	result.ReadSet = e.readSetSnapshot()
	return result, nil
}

func (e *Engine) preflightInverse(atom Atom) error {
	if atom.Inverse == nil {
		return ErrConflict
	}
	inverse := atom.Inverse
	current, err := e.state(inverse.After.Path)
	if err != nil {
		return err
	}
	if !stateEqual(current, inverse.After) {
		return ErrConflict
	}
	if inverse.Kind == AtomKindRestoreQuarantine {
		if inverse.ExpiresAtMS > 0 && time.Now().UnixMilli() > inverse.ExpiresAtMS {
			return ErrExpired
		}
		if err := e.verifyQuarantine(inverse); err != nil {
			return err
		}
	}
	if inverse.Kind == AtomKindRenameBack {
		source, err := e.state(inverse.SourcePath)
		if err != nil {
			return err
		}
		if source.Exists {
			return ErrConflict
		}
	}
	return nil
}

func (e *Engine) inverseAtom(atom Atom) error {
	if atom.Inverse == nil {
		return ErrConflict
	}
	inverse := atom.Inverse
	if err := e.preflightInverse(atom); err != nil {
		return err
	}
	target := inverse.After.Path
	switch inverse.Kind {
	case AtomKindSpliceRestore:
		if !inverse.Before.Exists {
			if err := e.root.Remove(target); err != nil {
				return err
			}
		} else {
			data, err := os.ReadFile(filepath.Join(e.dataDir, filepath.FromSlash(inverse.Backup)))
			if err != nil || len(data) > 8<<20 {
				return ErrUnresolved
			}
			digest := sha256.Sum256(data)
			if inverse.Before.SHA256 != hex.EncodeToString(digest[:]) {
				return ErrUnresolved
			}
			file, err := e.root.OpenFile(target, os.O_RDWR, 0)
			if err != nil {
				return err
			}
			if _, err := file.WriteAt(data, 0); err != nil {
				_ = file.Close()
				return err
			}
			if err := file.Truncate(int64(len(data))); err != nil {
				_ = file.Close()
				return err
			}
			if err := file.Chmod(fs.FileMode(inverse.Before.Mode)); err != nil {
				_ = file.Close()
				return err
			}
			if err := file.Sync(); err != nil {
				_ = file.Close()
				return err
			}
			if err := file.Close(); err != nil {
				return err
			}
		}
	case AtomKindRestoreQuarantine:
		if err := e.restoreQuarantine(inverse); err != nil {
			return err
		}
	case AtomKindRmdir:
		entries, err := e.root.Open(target)
		if err != nil {
			return err
		}
		names, readErr := entries.Readdirnames(1)
		_ = entries.Close()
		if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, fs.ErrClosed) && !errors.Is(readErr, os.ErrNotExist) {
			return ErrConflict
		}
		if len(names) != 0 {
			return ErrConflict
		}
		if err := e.root.Remove(target); err != nil {
			return err
		}
	case AtomKindMkdir:
		if err := e.root.Mkdir(target, fs.FileMode(inverse.Before.Mode)); err != nil {
			return err
		}
	case AtomKindRenameBack:
		if err := e.root.Rename(target, inverse.SourcePath); err != nil {
			return err
		}
	default:
		return ErrUnresolved
	}
	expected := inverse.Before
	observed, err := e.state(expected.Path)
	if err != nil {
		return err
	}
	if !stateEqual(observed, expected) {
		return ErrConflict
	}
	e.recordState(expected.Path)
	return nil
}

func (e *Engine) verifyQuarantine(inverse *Inverse) error {
	if inverse.Backup == "" || filepath.IsAbs(inverse.Backup) || stringsContainParent(inverse.Backup) {
		return ErrUnresolved
	}
	data, err := os.ReadFile(filepath.Join(e.dataDir, filepath.FromSlash(inverse.Backup)))
	if err != nil || len(data) > 8<<20 {
		return ErrUnresolved
	}
	digest := sha256.Sum256(data)
	if hex.EncodeToString(digest[:]) != inverse.QuarantineSHA256 {
		return ErrUnresolved
	}
	return nil
}

func (e *Engine) restoreQuarantine(inverse *Inverse) error {
	if err := e.verifyQuarantine(inverse); err != nil {
		return err
	}
	quarantinePath := filepath.Join(e.dataDir, filepath.FromSlash(inverse.Backup))
	data, err := os.ReadFile(quarantinePath)
	if err != nil {
		return ErrUnresolved
	}
	file, err := e.root.OpenFile(inverse.Before.Path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, fs.FileMode(inverse.Before.Mode))
	if err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return ErrUnresolved
	}
	if err := file.Chmod(fs.FileMode(inverse.Before.Mode)); err != nil {
		_ = file.Close()
		return ErrUnresolved
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return ErrUnresolved
	}
	if err := file.Close(); err != nil {
		return ErrUnresolved
	}
	if err := os.Remove(quarantinePath); err != nil {
		return ErrUnresolved
	}
	metadataPath := filepath.Join(filepath.Dir(quarantinePath), "metadata.json")
	if err := os.Remove(metadataPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return ErrUnresolved
	}
	return nil
}

func (e *Engine) PurgeQuarantine(ctx context.Context, atomID string, receipt access.BreakGlassReceipt) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if receipt.TargetAction != "force_purge_quarantine" || receipt.TargetID != atomID {
		return access.ErrInvalidPledge
	}
	if err := access.VerifyReceipt(receipt); err != nil {
		return err
	}
	if !id.IsValid(atomID, "atm") {
		return ErrPathUnsafe
	}
	quarantinePath := filepath.Join(e.dataDir, "workspace-quarantine", atomID)
	if err := os.RemoveAll(quarantinePath); err != nil {
		return errors.New("filesystem: quarantine purge failed")
	}
	return nil
}

func stringsContainParent(value string) bool {
	for _, component := range filepath.SplitList(value) {
		if component == ".." {
			return true
		}
	}
	return strings.Contains(filepath.ToSlash(value), "../")
}
