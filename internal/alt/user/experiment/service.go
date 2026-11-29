package experiment

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/configuration"
	"reassay/internal/alt/kernel/filesystem"
	"reassay/internal/alt/kernel/id"
	"reassay/internal/alt/kernel/journal"
	"reassay/internal/alt/kernel/tape"
	"reassay/internal/alt/user/project"
	"reassay/internal/alt/user/workspace"
)

const (
	experimentAggregate = "experiment"
	recordedKind        = "experiment.recorded"
)

type Service struct {
	store          *journal.Store
	projects       *project.Service
	workspaces     *workspace.Service
	configurations *configuration.Service
	tapes          *tape.Service
	projection     *journal.Projection[experimentProjection]
	mu             sync.Mutex
}

func New(store *journal.Store, projects *project.Service, workspaces *workspace.Service, configurations *configuration.Service, tapes *tape.Service) (*Service, error) {
	if store == nil || projects == nil || workspaces == nil || configurations == nil || tapes == nil {
		return nil, errors.New("experiment: dependencies are required")
	}
	projection, err := journal.NewProjection(store, experimentProjection{Experiments: make(map[string]Experiment)}, reduceExperiment)
	if err != nil {
		return nil, err
	}
	return &Service{store: store, projects: projects, workspaces: workspaces, configurations: configurations, tapes: tapes, projection: projection}, nil
}

func (s *Service) Create(ctx context.Context, caller access.Caller, input CreateInput) (Experiment, error) {
	if err := ctx.Err(); err != nil {
		return Experiment{}, err
	}
	if !caller.Admin && access.Evaluate(caller, "experiment", "*", access.VerbWrite, "") != nil {
		return Experiment{}, ErrForbidden
	}
	clean, err := s.validateInput(ctx, caller, input)
	if err != nil {
		return Experiment{}, err
	}
	experimentID, err := id.New("exp")
	if err != nil {
		return Experiment{}, err
	}
	experiment := Experiment{ID: experimentID, Name: clean.Name, Description: clean.Description, ProjectID: clean.ProjectID, Arms: clean.Arms, Tasks: clean.Tasks, Runs: []ExperimentRun{}, State: "ready", CreatedAt: s.store.Clock().Now(), UpdatedAt: s.store.Clock().Now()}
	state, err := s.projection.Commit(ctx, []journal.Event{{Kind: recordedKind, AggregateType: experimentAggregate, AggregateID: experimentID, Payload: experimentEventPayload{Experiment: experiment}}}, func(state experimentProjection) experimentProjection {
		return cloneProjection(state)
	})
	if err != nil {
		return Experiment{}, err
	}
	return cloneExperiment(state.Experiments[experimentID]), nil
}

func (s *Service) Get(ctx context.Context, caller access.Caller, experimentID string) (Experiment, error) {
	if err := ctx.Err(); err != nil {
		return Experiment{}, err
	}
	if !id.IsValid(experimentID, "exp") {
		return Experiment{}, ErrNotFound
	}
	if !caller.Admin && access.Evaluate(caller, "experiment", experimentID, access.VerbRead, "") != nil {
		return Experiment{}, ErrForbidden
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return Experiment{}, err
	}
	experiment, exists := state.Experiments[experimentID]
	if !exists {
		return Experiment{}, ErrNotFound
	}
	return cloneExperiment(experiment), nil
}

func (s *Service) List(ctx context.Context, caller access.Caller) ([]Experiment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !caller.Admin && access.Evaluate(caller, "experiment", "*", access.VerbRead, "") != nil {
		return nil, ErrForbidden
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Experiment, 0, len(state.Order))
	for _, experimentID := range state.Order {
		items = append(items, cloneExperiment(state.Experiments[experimentID]))
	}
	return items, nil
}

func (s *Service) Run(ctx context.Context, caller access.Caller, experimentID string) (Experiment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, err := s.Get(ctx, caller, experimentID)
	if err != nil {
		return Experiment{}, err
	}
	if current.State == "running" {
		return Experiment{}, ErrConflict
	}
	current.Runs = []ExperimentRun{}
	current.State = "running"
	current.UpdatedAt = s.store.Clock().Now()
	if err := s.record(ctx, current); err != nil {
		return Experiment{}, err
	}
	failed := false
	for _, task := range current.Tasks {
		for _, arm := range current.Arms {
			if err := ctx.Err(); err != nil {
				failed = true
				break
			}
			run, runErr := s.runPair(ctx, caller, current, task, arm)
			current.Runs = append(current.Runs, run)
			current.UpdatedAt = s.store.Clock().Now()
			if runErr != nil {
				failed = true
				run.Status = "failed"
				run.Verdict = "fail"
				run.Message = "the experiment arm did not complete"
			}
			if err := s.record(ctx, current); err != nil {
				return Experiment{}, err
			}
			if failed {
				break
			}
		}
		if failed {
			break
		}
	}
	if failed {
		current.State = "failed"
	} else {
		current.State = "completed"
	}
	current.UpdatedAt = s.store.Clock().Now()
	if err := s.record(ctx, current); err != nil {
		return Experiment{}, err
	}
	return cloneExperiment(current), nil
}

func (s *Service) runPair(ctx context.Context, caller access.Caller, experiment Experiment, task ExperimentTask, arm ExperimentArm) (run ExperimentRun, resultErr error) {
	started := time.Now()
	defer func() { run.LatencyMS = time.Since(started).Milliseconds() }()
	traceBytes := make([]byte, 16)
	if _, err := rand.Read(traceBytes); err != nil {
		return ExperimentRun{}, err
	}
	traceID := hex.EncodeToString(traceBytes)
	run = ExperimentRun{ArmName: arm.Name, TaskID: task.ID, OperationIDs: []string{}, Status: "running", TraceID: traceID, Verdict: "pending"}
	if task.ExpectedSHA256 != "" {
		digest, err := s.workspaces.TreeDigest(ctx, caller, task.WorkspaceID)
		if err != nil || digest != task.ExpectedSHA256 {
			return run, ErrConflict
		}
	}
	titleRunes := []rune(experiment.Name + " / " + arm.Name + " / " + task.ID)
	if len(titleRunes) > 200 {
		titleRunes = titleRunes[:200]
	}
	session, err := s.tapes.Create(ctx, caller, tape.CreateInput{Title: string(titleRunes), ProjectID: experiment.ProjectID, WorkspaceID: task.WorkspaceID})
	if err != nil {
		return run, err
	}
	run.SessionID = session.ID
	turn, err := s.tapes.Send(ctx, caller, session.ID, tape.SendInput{ExpectedSeq: session.NextSeq - 1, IdempotencyKey: experiment.ID + ":" + task.ID + ":" + arm.Name, ConfigurationID: arm.ConfigurationID, ConfigurationRevision: arm.ConfigurationRevision, WorkspaceID: task.WorkspaceID, Content: task.Prompt})
	if err != nil {
		return run, err
	}
	if turn.Status != tape.StatusResponded {
		run.Status = "failed"
		run.Verdict = "fail"
		run.Message = "the model turn did not respond"
	}
	if strings.TrimSpace(task.SeedSource) != "" {
		operation, executeErr := s.workspaces.Execute(ctx, caller, task.WorkspaceID, task.SeedSource)
		if executeErr != nil {
			run.OperationIDs = append(run.OperationIDs, operation.ID)
			return run, executeErr
		}
		if operation.Status == "succeeded" && operationMutates(operation) {
			run.OperationIDs = append(run.OperationIDs, operation.ID)
		} else if operation.Status != "succeeded" {
			run.Status = "failed"
			run.Verdict = "fail"
			run.Message = "the task seed did not commit"
		}
	}
	if strings.TrimSpace(arm.Command) != "" {
		operation, executeErr := s.workspaces.Execute(ctx, caller, task.WorkspaceID, arm.Command)
		if executeErr != nil {
			run.OperationIDs = append(run.OperationIDs, operation.ID)
			return run, executeErr
		}
		if operation.Status == "succeeded" && operationMutates(operation) {
			run.OperationIDs = append(run.OperationIDs, operation.ID)
		} else if operation.Status != "succeeded" {
			run.Status = "failed"
			run.Verdict = "fail"
			run.Message = "the workspace command did not commit"
		}
	}
	if len(run.OperationIDs) > 0 {
		cleanupContext := context.WithoutCancel(ctx)
		if _, err := s.workspaces.UndoGroup(cleanupContext, caller, run.OperationIDs); err != nil {
			run.Status = "failed"
			run.Verdict = "fail"
			run.Message = "reverse unwind could not be confirmed"
			return run, err
		}
	}
	if task.ExpectedSHA256 != "" {
		digest, err := s.workspaces.TreeDigest(ctx, caller, task.WorkspaceID)
		if err != nil || digest != task.ExpectedSHA256 {
			run.Status = "failed"
			run.Verdict = "fail"
			run.Message = "workspace baseline was not restored"
			return run, ErrConflict
		}
	}
	if run.Status == "running" {
		run.Status = "completed"
		run.Verdict = "pass"
	}
	return run, nil
}

func operationMutates(operation workspace.Operation) bool {
	for _, stage := range operation.Stages {
		for _, atom := range stage.Atoms {
			if atom.Status == "succeeded" && atom.Inverse != nil {
				return true
			}
		}
	}
	return false
}

func (s *Service) PromoteArm(ctx context.Context, caller access.Caller, experimentID, armName string) (project.ProjectView, error) {
	experiment, err := s.Get(ctx, caller, experimentID)
	if err != nil {
		return project.ProjectView{}, err
	}
	if experiment.State != "completed" {
		return project.ProjectView{}, ErrConflict
	}
	winning := false
	for _, run := range experiment.Runs {
		if run.ArmName == armName && run.Verdict == "pass" && run.Status == "completed" {
			winning = true
			break
		}
	}
	if !winning {
		return project.ProjectView{}, ErrConflict
	}
	for _, arm := range experiment.Arms {
		if arm.Name == armName {
			return s.projects.ReplaceWorkflow(ctx, caller, experiment.ProjectID, arm.ConfigurationID, arm.ConfigurationRevision)
		}
	}
	return project.ProjectView{}, ErrNotFound
}

func (s *Service) validateInput(ctx context.Context, caller access.Caller, input CreateInput) (CreateInput, error) {
	name := strings.TrimSpace(input.Name)
	description := strings.TrimSpace(input.Description)
	if name == "" || utf8.RuneCountInString(name) > 120 || utf8.RuneCountInString(description) > 2000 || !id.IsValid(input.ProjectID, "prj") {
		return CreateInput{}, ErrInvalidInput
	}
	if _, err := s.projects.Get(ctx, caller, input.ProjectID); err != nil {
		return CreateInput{}, err
	}
	if len(input.Arms) < 2 || len(input.Arms) > 32 || len(input.Tasks) == 0 || len(input.Tasks) > 1000 {
		return CreateInput{}, ErrInvalidInput
	}
	arms := make([]ExperimentArm, len(input.Arms))
	armNames := make(map[string]bool)
	for index, arm := range input.Arms {
		if arm.Name == "" || len(arm.Name) > 120 || armNames[arm.Name] || len(arm.Command) > 1<<20 {
			return CreateInput{}, ErrInvalidInput
		}
		armNames[arm.Name] = true
		if _, err := s.configurations.ResolveRevision(ctx, caller, arm.ConfigurationID, arm.ConfigurationRevision); err != nil {
			return CreateInput{}, err
		}
		if arm.Command != "" {
			if _, _, err := filesystem.Compile(nil, arm.Command); err != nil {
				return CreateInput{}, ErrInvalidInput
			}
		}
		arms[index] = arm
	}
	tasks := make([]ExperimentTask, len(input.Tasks))
	taskIDs := make(map[string]bool)
	for index, task := range input.Tasks {
		if task.ID == "" || len(task.ID) > 120 || taskIDs[task.ID] || task.Prompt == "" || len(task.Prompt) > 1<<20 || len(task.SeedSource) > 1<<20 {
			return CreateInput{}, ErrInvalidInput
		}
		taskIDs[task.ID] = true
		if _, err := s.workspaces.Resolve(ctx, task.WorkspaceID); err != nil {
			return CreateInput{}, err
		}
		if task.ExpectedSHA256 != "" && len(task.ExpectedSHA256) != 64 {
			return CreateInput{}, ErrInvalidInput
		}
		if task.SeedSource != "" {
			if _, _, err := filesystem.Compile(nil, task.SeedSource); err != nil {
				return CreateInput{}, ErrInvalidInput
			}
		}
		tasks[index] = task
	}
	return CreateInput{Name: name, Description: description, ProjectID: input.ProjectID, Arms: arms, Tasks: tasks}, nil
}

func (s *Service) record(ctx context.Context, experiment Experiment) error {
	_, err := s.projection.Commit(ctx, []journal.Event{{Kind: recordedKind, AggregateType: experimentAggregate, AggregateID: experiment.ID, Payload: experimentEventPayload{Experiment: experiment}}}, func(state experimentProjection) experimentProjection {
		return cloneProjection(state)
	})
	return err
}

func reduceExperiment(state experimentProjection, record journal.Record) (experimentProjection, error) {
	if record.AggregateType != experimentAggregate {
		return state, nil
	}
	if !id.IsValid(record.AggregateID, "exp") || record.Kind != recordedKind {
		return state, ErrInvalidInput
	}
	var payload experimentEventPayload
	if err := json.Unmarshal(record.Payload, &payload); err != nil || payload.Experiment.ID != record.AggregateID {
		return state, ErrInvalidInput
	}
	experiment := cloneExperiment(payload.Experiment)
	if experiment.State != "ready" && experiment.State != "running" && experiment.State != "completed" && experiment.State != "failed" {
		return state, ErrInvalidInput
	}
	next := cloneProjection(state)
	if _, exists := next.Experiments[record.AggregateID]; !exists {
		if experiment.State != "ready" {
			return state, ErrInvalidInput
		}
		experiment.CreatedAt = record.Timestamp
		experiment.UpdatedAt = record.Timestamp
		next.Order = append(next.Order, record.AggregateID)
	} else {
		previous := next.Experiments[record.AggregateID]
		if previous.State == "running" && experiment.State != "running" && experiment.State != "failed" && experiment.State != "completed" {
			return state, ErrInvalidInput
		}
		if previous.State == "completed" || previous.State == "failed" {
			if experiment.State != previous.State && experiment.State != "running" {
				return state, ErrInvalidInput
			}
		}
		experiment.CreatedAt = previous.CreatedAt
		experiment.UpdatedAt = record.Timestamp
	}
	next.Experiments[record.AggregateID] = experiment
	return next, nil
}

func cloneProjection(state experimentProjection) experimentProjection {
	next := experimentProjection{Experiments: make(map[string]Experiment, len(state.Experiments)), Order: append([]string(nil), state.Order...)}
	for key, experiment := range state.Experiments {
		next.Experiments[key] = cloneExperiment(experiment)
	}
	return next
}

func cloneExperiment(experiment Experiment) Experiment {
	experiment.Arms = append([]ExperimentArm(nil), experiment.Arms...)
	experiment.Tasks = append([]ExperimentTask(nil), experiment.Tasks...)
	experiment.Runs = append([]ExperimentRun(nil), experiment.Runs...)
	for index := range experiment.Runs {
		experiment.Runs[index].OperationIDs = append([]string(nil), experiment.Runs[index].OperationIDs...)
	}
	sort.SliceStable(experiment.Runs, func(left, right int) bool {
		if experiment.Runs[left].TaskID == experiment.Runs[right].TaskID {
			return experiment.Runs[left].ArmName < experiment.Runs[right].ArmName
		}
		return experiment.Runs[left].TaskID < experiment.Runs[right].TaskID
	})
	return experiment
}
