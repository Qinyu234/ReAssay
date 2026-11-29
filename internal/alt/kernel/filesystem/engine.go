package filesystem

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/clock"
	"reassay/internal/alt/kernel/id"
	"reassay/internal/alt/kernel/journal"
)

const quarantineTTL = 24 * time.Hour

type Engine struct {
	root            *os.Root
	dataDir         string
	cwd             string
	clock           *clock.Clock
	StageHook       func(int)
	BeforeStage     func(int) error
	BeforePivot     func() error
	VerifyHook      func(Atom) error
	mutated         map[string]bool
	readSet         map[string]PathState
	quarantineBytes int64
}

func OpenEngine(root *os.Root, dataDir string) (*Engine, error) {
	if root == nil {
		return nil, errors.New("filesystem: root is required")
	}
	directory, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, ErrPathUnsafe
	}
	if filepath.Base(directory) != ".reassay" {
		directory = filepath.Join(directory, ".reassay")
	}
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, errors.New("filesystem: evidence directory unavailable")
	}
	if err := journal.SecurePath(directory, true); err != nil {
		return nil, errors.New("filesystem: evidence permissions failed")
	}
	node, err := id.New("node")
	if err != nil {
		return nil, err
	}
	hlc, err := clock.New(node)
	if err != nil {
		return nil, err
	}
	usage, err := quarantineUsage(directory)
	if err != nil {
		return nil, errors.New("filesystem: quarantine evidence is invalid")
	}
	return &Engine{root: root, dataDir: directory, clock: hlc, mutated: make(map[string]bool), readSet: make(map[string]PathState), quarantineBytes: usage}, nil
}

func Execute(ctx context.Context, root *os.Root, dataDir string, plan Plan) (TxResult, error) {
	engine, err := OpenEngine(root, dataDir)
	if err != nil {
		return TxResult{}, err
	}
	return engine.Execute(ctx, plan)
}

func Undo(ctx context.Context, root *os.Root, dataDir string, result TxResult) (TxResult, error) {
	engine, err := OpenEngine(root, dataDir)
	if err != nil {
		return TxResult{}, err
	}
	return engine.Undo(ctx, result)
}

func (e *Engine) Execute(ctx context.Context, plan Plan) (TxResult, error) {
	if err := ctx.Err(); err != nil {
		return TxResult{}, err
	}
	if plan.ID == "" {
		plan.ID, _ = id.New("op")
	}
	if len(plan.Stages) == 0 {
		return TxResult{}, ErrInvalidCommand
	}
	e.cwd = "."
	e.mutated = make(map[string]bool)
	e.readSet = make(map[string]PathState)
	result := TxResult{ID: plan.ID, Decision: access.Decision{Outcome: access.OutcomeApplied}, Status: StatusRunning, StartedAt: e.clock.Now(), VerifyAfter: plan.VerifyAfter}
	for _, stagePlan := range plan.Stages {
		stage := Stage{Index: stagePlan.Index, Raw: stagePlan.Raw, Command: stagePlan.Commands[0].Name, Status: StatusPending, Atoms: make([]Atom, len(stagePlan.Atoms))}
		for index, atomPlan := range stagePlan.Atoms {
			stage.Atoms[index] = Atom{ID: atomPlan.ID, Kind: atomPlan.Kind, StageIndex: stagePlan.Index, Paths: append([]string(nil), atomPlan.Paths...), Status: StatusPending}
		}
		result.Stages = append(result.Stages, stage)
	}
	committed := make([]*Atom, 0)
	for stageIndex := range result.Stages {
		if err := ctx.Err(); err != nil {
			return e.failAndRollback(ctx, &result, committed, stageIndex, Failure{Code: "cancelled", Message: "operation was cancelled"}, access.OutcomeDenied, err)
		}
		if e.BeforeStage != nil {
			if err := e.BeforeStage(stageIndex); err != nil {
				if errors.Is(err, ErrConflict) {
					return e.failAndRollback(ctx, &result, committed, stageIndex, Failure{Code: "conflict", Message: "causal read set changed"}, access.OutcomeHaltedByConflict, err)
				}
				return e.failAndRollback(ctx, &result, committed, stageIndex, Failure{Code: "internal", Message: "stage validation failed"}, access.OutcomeDenied, err)
			}
		}
		if err := e.validateReadSet(); err != nil {
			return e.failAndRollback(ctx, &result, committed, stageIndex, Failure{Code: "conflict", Message: "causal read set changed"}, access.OutcomeHaltedByConflict, err)
		}
		result.Stages[stageIndex].Status = StatusRunning
		stagePlan := plan.Stages[stageIndex]
		var output []byte
		var stageErr error
		if len(stagePlan.Atoms) == 1 && stagePlan.Atoms[0].Kind == AtomKindReadFile {
			output, stageErr = e.runPipeline(ctx, stagePlan.Commands)
			if stageErr == nil {
				atom := &result.Stages[stageIndex].Atoms[0]
				started := e.clock.Now()
				atom.StartedAt = &started
				atom.Result = json.RawMessage(mustJSON(map[string]any{"text": string(output), "bytes": len(output)}))
				finished := e.clock.Now()
				atom.FinishedAt = &finished
				atom.Status = StatusSucceeded
				result.Stages[stageIndex].Status = StatusSucceeded
			}
		} else if len(stagePlan.Atoms) > 0 && stagePlan.Atoms[0].Kind == AtomKindSplice && (stagePlan.Atoms[0].Dynamic || stagePlan.Commands[len(stagePlan.Commands)-1].Name == "echo") {
			output, stageErr = e.runPipeline(ctx, stagePlan.Commands)
			if stageErr == nil {
				for atomIndex := range result.Stages[stageIndex].Atoms {
					stageErr = e.applyAtom(ctx, plan, &result.Stages[stageIndex].Atoms[atomIndex], stagePlan.Atoms[atomIndex], output)
					if stageErr != nil {
						break
					}
					committed = append(committed, &result.Stages[stageIndex].Atoms[atomIndex])
				}
			}
		} else {
			for atomIndex := range result.Stages[stageIndex].Atoms {
				stageErr = e.applyAtom(ctx, plan, &result.Stages[stageIndex].Atoms[atomIndex], stagePlan.Atoms[atomIndex], nil)
				if stageErr != nil {
					break
				}
				committed = append(committed, &result.Stages[stageIndex].Atoms[atomIndex])
			}
		}
		if stageErr != nil {
			failure := failureFor(stageErr)
			outcome := access.OutcomeDenied
			if errors.Is(stageErr, ErrConflict) {
				outcome = access.OutcomeHaltedByConflict
			}
			return e.failAndRollback(ctx, &result, committed, stageIndex, failure, outcome, stageErr)
		}
		if len(stagePlan.Atoms) > 0 {
			result.Stages[stageIndex].Status = StatusSucceeded
		}
		if e.StageHook != nil {
			e.StageHook(stageIndex)
		}
	}
	if plan.Pivot {
		if e.BeforePivot != nil {
			if err := e.BeforePivot(); err != nil {
				return e.failAndRollback(ctx, &result, committed, -1, Failure{Code: "conflict", Message: "irreversible pivot was halted"}, access.OutcomeHaltedByConflict, err)
			}
		}
		if err := e.validateReadSet(); err != nil {
			return e.failAndRollback(ctx, &result, committed, -1, Failure{Code: "conflict", Message: "causal read set changed before the pivot"}, access.OutcomeHaltedByConflict, ErrConflict)
		}
	}
	result.Status = StatusSucceeded
	finished := e.clock.Now()
	result.FinishedAt = &finished
	result.ReadSet = e.readSetSnapshot()
	return result, nil
}

func (e *Engine) applyAtom(ctx context.Context, plan Plan, atom *Atom, planAtom AtomPlan, input []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	started := e.clock.Now()
	atom.StartedAt = &started
	atom.Status = StatusRunning
	var err error
	switch planAtom.Kind {
	case AtomKindSplice:
		err = e.applySplice(planAtom, input, atom, plan.VerifyAfter)
	case AtomKindUnlinkQuarantine:
		err = e.applyQuarantine(planAtom, atom, plan.VerifyAfter)
	case AtomKindMkdir:
		err = e.applyMkdir(planAtom, atom, plan.VerifyAfter)
	case AtomKindRename:
		err = e.applyRename(planAtom, atom, plan.VerifyAfter)
	default:
		err = ErrInvalidCommand
	}
	if err != nil {
		atom.Failure = failurePointer(failureFor(err))
		atom.Status = StatusFailed
		finished := e.clock.Now()
		atom.FinishedAt = &finished
		return err
	}
	if e.VerifyHook != nil {
		if err := e.VerifyHook(*atom); err != nil {
			if rollbackErr := e.inverseAtom(*atom); rollbackErr != nil {
				atom.Status = StatusUnresolved
				atom.Failure = failurePointer(Failure{Code: "unresolved", Message: "post-commit verification and rollback failed"})
				return ErrUnresolved
			}
			atom.Status = StatusRolledBack
			atom.Failure = failurePointer(failureFor(err))
			finished := e.clock.Now()
			atom.FinishedAt = &finished
			return err
		}
	}
	atom.Status = StatusSucceeded
	finished := e.clock.Now()
	atom.FinishedAt = &finished
	for _, affected := range atom.Paths {
		e.mutated[affected] = true
	}
	return nil
}

func (e *Engine) applySplice(planAtom AtomPlan, input []byte, atom *Atom, verify bool) error {
	target, err := e.resolvePath(planAtom.TargetPath, false)
	if err != nil {
		return err
	}
	atom.Paths = []string{target}
	if len(planAtom.Paths) > 1 && planAtom.SourcePath != "" {
		source, sourceErr := e.resolvePath(planAtom.SourcePath, false)
		if sourceErr != nil {
			return sourceErr
		}
		atom.Paths = []string{source, target}
	}
	before, err := e.state(target)
	if err != nil {
		return err
	}
	var old []byte
	if before.Exists {
		if before.Kind != "file" {
			return ErrPathUnsafe
		}
		old, err = e.root.ReadFile(target)
		if err != nil {
			return err
		}
	}
	var updated []byte
	switch {
	case planAtom.Truncate:
		updated = make([]byte, planAtom.Size)
		copy(updated, old)
	case planAtom.Sed != nil:
		updated, err = applySed(old, *planAtom.Sed)
	case planAtom.CreateOnly && len(planAtom.Paths) > 1:
		source, resolveErr := e.resolvePath(planAtom.SourcePath, false)
		if resolveErr != nil {
			return resolveErr
		}
		sourceState, stateErr := e.state(source)
		if stateErr != nil {
			return stateErr
		}
		if !sourceState.Exists || sourceState.Kind != "file" || before.Exists {
			return ErrConflict
		}
		updated, err = e.root.ReadFile(source)
	case planAtom.Append:
		inserted := input
		if !planAtom.Dynamic {
			inserted = []byte(planAtom.Text)
		}
		updated = append(append([]byte(nil), old...), inserted...)
	case len(planAtom.Paths) > 0 && planAtom.TargetPath != "" && planAtom.Text == "" && input == nil && planAtom.Size == 0 && planAtom.Sed == nil && !planAtom.CreateOnly:
		updated = input
	default:
		updated = input
		if planAtom.Text != "" || !planAtom.Dynamic && planAtom.TargetPath != "" {
			updated = []byte(planAtom.Text)
		}
	}
	if err != nil {
		return err
	}
	if len(updated) > 8<<20 {
		return ErrTooLarge
	}
	offset, deleteLength, inserted := minimalDiff(old, updated)
	after := PathState{Path: before.Path, Exists: true, Kind: "file", Size: int64(len(updated)), Mode: before.Mode}
	if !before.Exists {
		after.Mode = hostFileMode(0o600)
	}
	digest := sha256.Sum256(updated)
	after.SHA256 = hex.EncodeToString(digest[:])
	insertDigest := sha256.Sum256(inserted)
	backup := ""
	if before.Exists {
		backup, err = e.writeEvidence(atom.ID, old)
		if err != nil {
			return err
		}
	}
	inverse := &Inverse{Kind: AtomKindSpliceRestore, Backup: backup, Before: before, After: after, PreviousLen: int64(len(old)), Offset: int64(offset), DeleteLength: int64(deleteLength), InsertSHA256: hex.EncodeToString(insertDigest[:])}
	prepared := e.clock.Now()
	atom.PreparedAt = &prepared
	atom.Inverse = inverse
	current, err := e.state(target)
	if err != nil {
		return err
	}
	if !stateEqual(current, before) {
		return ErrConflict
	}
	if before.Exists {
		file, err := e.root.OpenFile(target, os.O_RDWR, 0)
		if err != nil {
			return err
		}
		if deleteLength > 0 || len(inserted) > 0 {
			if _, err := file.WriteAt(inserted, int64(offset)); err != nil {
				_ = file.Close()
				return err
			}
		}
		if err := file.Truncate(int64(len(updated))); err != nil {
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
	} else {
		file, err := e.root.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		if _, err := file.Write(updated); err != nil {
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
	atom.Result = json.RawMessage(mustJSON(map[string]any{"offset": offset, "delete_length": deleteLength, "insert_bytes": len(inserted)}))
	if verify {
		observed, err := e.state(target)
		if err != nil {
			return err
		}
		if !stateEqual(observed, after) {
			return ErrConflict
		}
	}
	e.recordState(target)
	return nil
}

func (e *Engine) applyQuarantine(planAtom AtomPlan, atom *Atom, verify bool) error {
	target, err := e.resolvePath(planAtom.TargetPath, false)
	if err != nil {
		return err
	}
	atom.Paths = []string{target}
	before, err := e.state(target)
	if err != nil {
		return err
	}
	if !before.Exists || before.Kind != "file" {
		return ErrPathUnsafe
	}
	data, err := e.root.ReadFile(target)
	if err != nil {
		return err
	}
	digest := sha256.Sum256(data)
	digestHex := hex.EncodeToString(digest[:])
	if before.SHA256 != digestHex {
		return ErrConflict
	}
	if e.quarantineBytes+int64(len(data)) > 512<<20 {
		return ErrTooLarge
	}
	quarantinePath := filepath.Join(e.dataDir, "workspace-quarantine", atom.ID, "file")
	if err := writeRegularFile(quarantinePath, data, fs.FileMode(before.Mode)); err != nil {
		return err
	}
	metadata := quarantineMetadata{Path: target, SHA256: digestHex, Mode: before.Mode, CreatedAtMS: time.Now().UnixMilli(), ExpiresAtMS: time.Now().Add(quarantineTTL).UnixMilli()}
	if err := writeRegularFile(filepath.Join(filepath.Dir(quarantinePath), "metadata.json"), mustJSON(metadata), 0o600); err != nil {
		return errors.New("filesystem: quarantine evidence failed")
	}
	after := PathState{Path: before.Path, Exists: false, Kind: "missing"}
	inverse := &Inverse{Kind: AtomKindRestoreQuarantine, Backup: evidenceRelative(e.dataDir, quarantinePath), Before: before, After: after, SourcePath: target, QuarantineSHA256: digestHex, ExpiresAtMS: metadata.ExpiresAtMS}
	prepared := e.clock.Now()
	atom.PreparedAt = &prepared
	atom.Inverse = inverse
	current, err := e.state(target)
	if err != nil {
		return err
	}
	if !stateEqual(current, before) {
		return ErrConflict
	}
	if err := e.root.Remove(target); err != nil {
		return err
	}
	e.quarantineBytes += int64(len(data))
	atom.Result = json.RawMessage(mustJSON(map[string]any{"quarantined": true, "bytes": len(data)}))
	if verify {
		observed, err := e.state(target)
		if err != nil {
			return err
		}
		if !stateEqual(observed, after) {
			return ErrConflict
		}
	}
	e.recordState(target)
	return nil
}

func (e *Engine) applyMkdir(planAtom AtomPlan, atom *Atom, verify bool) error {
	target, err := e.resolvePath(planAtom.TargetPath, false)
	if err != nil {
		return err
	}
	atom.Paths = []string{target}
	before, err := e.state(target)
	if err != nil {
		return err
	}
	mode := planAtom.Mode
	if mode == 0 {
		mode = 0o755
	}
	var after PathState
	if planAtom.RemoveDirectory {
		if !before.Exists || before.Kind != "directory" {
			return ErrPathUnsafe
		}
		entries, err := e.root.Open(target)
		if err != nil {
			return err
		}
		names, readErr := entries.Readdirnames(1)
		_ = entries.Close()
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return ErrConflict
		}
		if len(names) != 0 {
			return ErrConflict
		}
		after = PathState{Path: before.Path, Exists: false, Kind: "missing"}
	} else {
		if before.Exists {
			return ErrConflict
		}
		after = PathState{Path: before.Path, Exists: true, Kind: "directory", Mode: hostDirectoryMode(mode)}
	}
	inverse := &Inverse{Kind: AtomKindMkdir, Before: before, After: after, SourcePath: target}
	if planAtom.RemoveDirectory {
		inverse.Kind = AtomKindRmdir
	}
	prepared := e.clock.Now()
	atom.PreparedAt = &prepared
	atom.Inverse = inverse
	current, err := e.state(target)
	if err != nil {
		return err
	}
	if !stateEqual(current, before) {
		return ErrConflict
	}
	if planAtom.RemoveDirectory {
		err = e.root.Remove(target)
	} else {
		err = e.root.Mkdir(target, fs.FileMode(mode))
	}
	if err != nil {
		return err
	}
	atom.Result = json.RawMessage(mustJSON(map[string]any{"directory": target}))
	if verify {
		observed, err := e.state(target)
		if err != nil {
			return err
		}
		if !stateEqual(observed, after) {
			return ErrConflict
		}
	}
	e.recordState(target)
	return nil
}

func (e *Engine) applyRename(planAtom AtomPlan, atom *Atom, verify bool) error {
	source, err := e.resolvePath(planAtom.SourcePath, true)
	if err != nil {
		return err
	}
	target, err := e.resolvePath(planAtom.TargetPath, false)
	if err != nil {
		return err
	}
	atom.Paths = []string{source, target}
	before, err := e.state(source)
	if err != nil {
		return err
	}
	targetBefore, err := e.state(target)
	if err != nil {
		return err
	}
	if !before.Exists || targetBefore.Exists {
		return ErrConflict
	}
	after := before
	after.Path = targetBefore.Path
	inverse := &Inverse{Kind: AtomKindRenameBack, Before: before, After: after, SourcePath: source, TargetPath: target, TargetBefore: &targetBefore}
	prepared := e.clock.Now()
	atom.PreparedAt = &prepared
	atom.Inverse = inverse
	current, err := e.state(source)
	if err != nil {
		return err
	}
	if !stateEqual(current, before) {
		return ErrConflict
	}
	if err := e.root.Rename(source, target); err != nil {
		return err
	}
	atom.Result = json.RawMessage(mustJSON(map[string]any{"source_path": source, "target_path": target}))
	if verify {
		observed, err := e.state(target)
		if err != nil {
			return err
		}
		if !stateEqual(observed, after) {
			return ErrConflict
		}
	}
	e.recordState(source)
	e.recordState(target)
	return nil
}

type quarantineMetadata struct {
	Path        string `json:"path"`
	SHA256      string `json:"sha256"`
	Mode        uint32 `json:"mode"`
	CreatedAtMS int64  `json:"created_at_ms"`
	ExpiresAtMS int64  `json:"expires_at_ms"`
}

func (e *Engine) writeEvidence(atomID string, data []byte) (string, error) {
	filePath := filepath.Join(e.dataDir, "workspace-backups", atomID, "before")
	if err := writeRegularFile(filePath, data, 0o600); err != nil {
		return "", err
	}
	return evidenceRelative(e.dataDir, filePath), nil
}

func evidenceRelative(directory, filePath string) string {
	relative, err := filepath.Rel(directory, filePath)
	if err != nil {
		return ""
	}
	return filepath.ToSlash(relative)
}

func writeRegularFile(filePath string, data []byte, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(filePath), 0o700); err != nil {
		return errors.New("filesystem: evidence directory failed")
	}
	if err := journal.SecurePath(filepath.Dir(filePath), true); err != nil {
		return errors.New("filesystem: evidence permissions failed")
	}
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return errors.New("filesystem: evidence already exists or cannot be written")
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return errors.New("filesystem: evidence write failed")
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return errors.New("filesystem: evidence sync failed")
	}
	if err := file.Close(); err != nil {
		return errors.New("filesystem: evidence close failed")
	}
	return journal.SecurePath(filePath, false)
}

func quarantineUsage(directory string) (int64, error) {
	root := filepath.Join(directory, "workspace-quarantine")
	entries, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	var total int64
	for _, entry := range entries {
		if !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			return 0, ErrPathUnsafe
		}
		files, err := os.ReadDir(filepath.Join(root, entry.Name()))
		if err != nil {
			return 0, err
		}
		for _, file := range files {
			if file.Name() != "file" {
				continue
			}
			if file.Type()&os.ModeSymlink != 0 {
				return 0, ErrPathUnsafe
			}
			info, err := file.Info()
			if err != nil || !info.Mode().IsRegular() {
				return 0, ErrPathUnsafe
			}
			total += info.Size()
		}
	}
	return total, nil
}

func hostFileMode(mode uint32) uint32 {
	if runtime.GOOS == "windows" {
		return 0o666
	}
	return mode
}

func hostDirectoryMode(mode uint32) uint32 {
	if runtime.GOOS == "windows" {
		return 0o777
	}
	return mode
}

func minimalDiff(before, after []byte) (int, int, []byte) {
	prefix := 0
	for prefix < len(before) && prefix < len(after) && before[prefix] == after[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(before)-prefix && suffix < len(after)-prefix && before[len(before)-1-suffix] == after[len(after)-1-suffix] {
		suffix++
	}
	return prefix, len(before) - prefix - suffix, append([]byte(nil), after[prefix:len(after)-suffix]...)
}

func applySed(data []byte, instruction SedInstruction) ([]byte, error) {
	text := string(data)
	lines := strings.Split(text, "\n")
	trailing := strings.HasSuffix(text, "\n")
	if trailing && len(lines) > 0 {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		return []byte{}, nil
	}
	start := instruction.Start - 1
	end := start
	if !instruction.Addressed {
		start = 0
		end = len(lines) - 1
	} else if instruction.End > 0 {
		end = instruction.End - 1
	}
	if start >= len(lines) {
		return nil, ErrInvalidCommand
	}
	if end >= len(lines) {
		end = len(lines) - 1
	}
	switch instruction.Action {
	case "d":
		lines = append(lines[:start], lines[end+1:]...)
	case "a":
		lines = append(lines[:end+1], append([]string{instruction.Text}, lines[end+1:]...)...)
	case "i":
		lines = append(lines[:start], append([]string{instruction.Text}, lines[start:]...)...)
	case "s":
		expression, err := compileRE2(instruction.Pattern, false)
		if err != nil {
			return nil, ErrInvalidCommand
		}
		for index := start; index <= end; index++ {
			replacement := strings.ReplaceAll(instruction.Replacement, "$", "$$")
			if instruction.Global {
				lines[index] = expression.ReplaceAllString(lines[index], replacement)
			} else {
				location := expression.FindStringIndex(lines[index])
				if location != nil {
					lines[index] = lines[index][:location[0]] + expression.ReplaceAllString(lines[index][location[0]:location[1]], replacement) + lines[index][location[1]:]
				}
			}
		}
	default:
		return nil, ErrInvalidCommand
	}
	output := strings.Join(lines, "\n")
	if trailing && instruction.Action != "d" {
		output += "\n"
	}
	if len(output) > 8<<20 {
		return nil, ErrTooLarge
	}
	return []byte(output), nil
}

func (e *Engine) failAndRollback(ctx context.Context, result *TxResult, committed []*Atom, failedStage int, failure Failure, outcome access.OutcomeKind, cause error) (TxResult, error) {
	result.Decision = access.Decision{Outcome: outcome, ReasonCode: failure.Code}
	result.Failure = &failure
	if failedStage >= 0 {
		result.Stages[failedStage].Failure = &failure
		if result.Stages[failedStage].Status == StatusRunning {
			result.Stages[failedStage].Status = StatusFailed
		}
		hasFailedAtom := false
		for _, atom := range result.Stages[failedStage].Atoms {
			if atom.Status == StatusFailed || atom.Status == StatusUnresolved {
				hasFailedAtom = true
				break
			}
		}
		if !hasFailedAtom {
			for atomIndex := range result.Stages[failedStage].Atoms {
				atom := &result.Stages[failedStage].Atoms[atomIndex]
				if atom.Status == StatusPending {
					atom.Status = StatusFailed
					atom.Failure = &failure
					finished := e.clock.Now()
					atom.FinishedAt = &finished
					break
				}
			}
		}
		for atomIndex := range result.Stages[failedStage].Atoms {
			if result.Stages[failedStage].Atoms[atomIndex].Status == StatusPending {
				result.Stages[failedStage].Atoms[atomIndex].Status = StatusSkipped
			}
		}
		for stageIndex := failedStage + 1; stageIndex < len(result.Stages); stageIndex++ {
			result.Stages[stageIndex].Status = StatusSkipped
			for atomIndex := range result.Stages[stageIndex].Atoms {
				result.Stages[stageIndex].Atoms[atomIndex].Status = StatusSkipped
			}
		}
	}
	rollbackFailed := false
	rolledStages := make(map[int]bool)
	for commitIndex := len(committed) - 1; commitIndex >= 0; commitIndex-- {
		atom := committed[commitIndex]
		if atom.Status != StatusSucceeded {
			continue
		}
		if err := e.inverseAtom(*atom); err != nil {
			rollbackFailed = true
			atom.Status = StatusUndoFailed
			atom.Failure = failurePointer(Failure{Code: "undo_failed", Message: "rollback could not be confirmed"})
		} else {
			atom.Status = StatusRolledBack
		}
		rolledStages[atom.StageIndex] = true
	}
	for stageIndex := range rolledStages {
		if rollbackFailed {
			result.Stages[stageIndex].Status = StatusUnresolved
		} else {
			result.Stages[stageIndex].Status = StatusRolledBack
		}
	}
	if rollbackFailed {
		result.Status = StatusUnresolved
	} else if len(committed) > 0 {
		result.Status = StatusRolledBack
	} else {
		result.Status = StatusFailed
	}
	finished := e.clock.Now()
	result.FinishedAt = &finished
	result.ReadSet = e.readSetSnapshot()
	if rollbackFailed {
		return *result, errors.Join(cause, ErrUnresolved)
	}
	return *result, cause
}

func failureFor(err error) Failure {
	switch {
	case errors.Is(err, ErrPathUnsafe):
		return Failure{Code: "path_unsafe", Message: "path is outside the registered grammar"}
	case errors.Is(err, ErrTooLarge):
		return Failure{Code: "too_large", Message: "file exceeds the allowed size"}
	case errors.Is(err, ErrConflict):
		return Failure{Code: "conflict", Message: "path state changed during the operation"}
	case errors.Is(err, ErrInvalidCommand):
		return Failure{Code: "invalid_command", Message: "command is not registered"}
	case errors.Is(err, ErrNotFound):
		return Failure{Code: "not_found", Message: "path was not found"}
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return Failure{Code: "cancelled", Message: "operation was cancelled"}
	default:
		return Failure{Code: "internal", Message: "filesystem operation failed"}
	}
}

func failurePointer(failure Failure) *Failure {
	return &failure
}

func mustJSON(value any) []byte {
	data, err := json.Marshal(value)
	if err != nil {
		return []byte(`{}`)
	}
	return data
}

func (e *Engine) recordState(relative string) {
	state, err := e.state(relative)
	if err == nil {
		e.readSet[state.Path] = state
	}
}

func (e *Engine) readSetSnapshot() []PathState {
	paths := make([]string, 0, len(e.readSet))
	for key := range e.readSet {
		paths = append(paths, key)
	}
	sortStrings(paths)
	states := make([]PathState, 0, len(paths))
	for _, key := range paths {
		states = append(states, e.readSet[key])
	}
	return states
}

func (e *Engine) validateReadSet() error {
	for key, witness := range e.readSet {
		if e.mutated[key] {
			continue
		}
		observed, err := e.state(key)
		if err != nil {
			return ErrConflict
		}
		if !stateEqual(observed, witness) {
			return ErrConflict
		}
	}
	return nil
}

func sortStrings(values []string) {
	for index := 1; index < len(values); index++ {
		for current := index; current > 0 && values[current] < values[current-1]; current-- {
			values[current], values[current-1] = values[current-1], values[current]
		}
	}
}

func (e *Engine) Root() *os.Root {
	return e.root
}

func (e *Engine) DataDir() string {
	return e.dataDir
}

func (e *Engine) SetWorkingDirectory(value string) {
	e.cwd = path.Clean(value)
}

func (e *Engine) WorkingDirectory() string {
	return e.cwd
}

func (e *Engine) Reset() {
	e.cwd = "."
	e.mutated = make(map[string]bool)
	e.readSet = make(map[string]PathState)
}
