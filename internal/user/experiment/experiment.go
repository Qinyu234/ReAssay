package experiment

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"reassay/internal/kernel/access"
	"reassay/internal/kernel/clock"
	"reassay/internal/kernel/id"
	"reassay/internal/user/workspace"
)

var (
	ErrNotFound     = errors.New("experiment: not found")
	ErrInvalidInput = errors.New("experiment: invalid input")
	ErrForbidden    = errors.New("experiment: forbidden")
	ErrConflict     = errors.New("experiment: conflict")
)

const (
	StatusReady    = "ready"
	StatusRunning  = "running"
	StatusFinished = "finished"
	StatusPromoted = "promoted"
)

type ArmInput struct {
	Name        string `json:"name"`
	WorkspaceID string `json:"workspace_id"`
	Source      string `json:"source"`
}

type Arm struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	WorkspaceID  string   `json:"workspace_id"`
	Source       string   `json:"source"`
	OperationIDs []string `json:"operation_ids"`
	Status       string   `json:"status"`
	Score        float64  `json:"score"`
}

type Experiment struct {
	ID         string           `json:"id"`
	Name       string           `json:"name"`
	Status     string           `json:"status"`
	Arms       []Arm            `json:"arms"`
	WinnerID   string           `json:"winner_id,omitempty"`
	CreatedAt  clock.Timestamp  `json:"created_at"`
	FinishedAt *clock.Timestamp `json:"finished_at,omitempty"`
}

type Service struct {
	workspaces  *workspace.Service
	clock       *clock.Clock
	mu          sync.Mutex
	experiments map[string]*Experiment
	order       []string
}

func New(workspaces *workspace.Service) (*Service, error) {
	if workspaces == nil {
		return nil, errors.New("experiment: workspace service is required")
	}
	hlc, err := clock.New("experiment")
	if err != nil {
		return nil, err
	}
	return &Service{
		workspaces:  workspaces,
		clock:       hlc,
		experiments: make(map[string]*Experiment),
		order:       []string{},
	}, nil
}

func cleanName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" || utf8.RuneCountInString(trimmed) > 120 {
		return "", fmt.Errorf("%w: name must contain 1..120 characters", ErrInvalidInput)
	}
	return trimmed, nil
}

func authorize(ctx context.Context, caller access.Caller) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !caller.Admin {
		return fmt.Errorf("%w: experiment operations require admin", ErrForbidden)
	}
	return nil
}

func (s *Service) Create(ctx context.Context, caller access.Caller, name string, inputs []ArmInput) (Experiment, error) {
	if err := authorize(ctx, caller); err != nil {
		return Experiment{}, err
	}
	clean, err := cleanName(name)
	if err != nil {
		return Experiment{}, err
	}
	if len(inputs) < 2 || len(inputs) > 8 {
		return Experiment{}, fmt.Errorf("%w: an experiment requires 2..8 arms", ErrInvalidInput)
	}
	seen := make(map[string]struct{}, len(inputs))
	arms := make([]Arm, 0, len(inputs))
	for _, input := range inputs {
		armName, err := cleanName(input.Name)
		if err != nil {
			return Experiment{}, err
		}
		if _, duplicate := seen[armName]; duplicate {
			return Experiment{}, fmt.Errorf("%w: duplicate arm name %q", ErrInvalidInput, armName)
		}
		seen[armName] = struct{}{}
		if strings.TrimSpace(input.Source) == "" {
			return Experiment{}, fmt.Errorf("%w: arm %q requires a command source", ErrInvalidInput, armName)
		}
		armID, err := id.New("arm")
		if err != nil {
			return Experiment{}, err
		}
		arms = append(arms, Arm{
			ID:           armID,
			Name:         armName,
			WorkspaceID:  input.WorkspaceID,
			Source:       input.Source,
			OperationIDs: []string{},
			Status:       StatusReady,
		})
	}
	experimentID, err := id.New("exp")
	if err != nil {
		return Experiment{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	experiment := &Experiment{ID: experimentID, Name: clean, Status: StatusReady, Arms: arms, CreatedAt: s.clock.Now()}
	s.experiments[experimentID] = experiment
	s.order = append(s.order, experimentID)
	return cloneExperiment(*experiment), nil
}

func (s *Service) Run(ctx context.Context, caller access.Caller, experimentID string) (Experiment, error) {
	if err := authorize(ctx, caller); err != nil {
		return Experiment{}, err
	}
	s.mu.Lock()
	experiment, ok := s.experiments[experimentID]
	if ok {
		if experiment.Status != StatusReady {
			s.mu.Unlock()
			return Experiment{}, fmt.Errorf("%w: experiment is %s", ErrConflict, experiment.Status)
		}
		experiment.Status = StatusRunning
	}
	s.mu.Unlock()
	if !ok {
		return Experiment{}, fmt.Errorf("%w: experiment %s", ErrNotFound, experimentID)
	}
	for i := range experiment.Arms {
		arm := &experiment.Arms[i]
		if err := ctx.Err(); err != nil {
			s.mu.Lock()
			experiment.Status = StatusReady
			s.mu.Unlock()
			return Experiment{}, err
		}
		operation, execErr := s.workspaces.Execute(ctx, caller, arm.WorkspaceID, arm.Source)
		if operation.ID != "" {
			arm.OperationIDs = append(arm.OperationIDs, operation.ID)
		}
		arm.Status = string(operation.Status)
		arm.Score = scoreOperation(operation)
		if execErr != nil && operation.ID == "" {
			arm.Status = "failed"
			arm.Score = 0
		}
	}
	sort.SliceStable(experiment.Arms, func(i, j int) bool { return experiment.Arms[i].Score > experiment.Arms[j].Score })
	finished := s.clock.Now()
	s.mu.Lock()
	experiment.Status = StatusFinished
	experiment.FinishedAt = &finished
	s.mu.Unlock()
	return cloneExperiment(*experiment), nil
}

func scoreOperation(operation workspace.Operation) float64 {
	if len(operation.Stages) == 0 {
		return 0
	}
	succeeded := 0
	for _, stage := range operation.Stages {
		if stage.Status == workspace.StatusSucceeded {
			succeeded++
		}
	}
	return float64(succeeded) / float64(len(operation.Stages))
}

func (s *Service) PromoteArm(ctx context.Context, caller access.Caller, experimentID, armID string) (Experiment, error) {
	if err := authorize(ctx, caller); err != nil {
		return Experiment{}, err
	}
	s.mu.Lock()
	experiment, ok := s.experiments[experimentID]
	if !ok {
		s.mu.Unlock()
		return Experiment{}, fmt.Errorf("%w: experiment %s", ErrNotFound, experimentID)
	}
	if experiment.Status != StatusFinished {
		s.mu.Unlock()
		return Experiment{}, fmt.Errorf("%w: experiment is %s", ErrConflict, experiment.Status)
	}
	found := false
	for _, arm := range experiment.Arms {
		if arm.ID == armID {
			found = true
		}
	}
	if !found {
		s.mu.Unlock()
		return Experiment{}, fmt.Errorf("%w: arm %s", ErrNotFound, armID)
	}
	var unwind []string
	for _, arm := range experiment.Arms {
		if arm.ID == armID {
			continue
		}
		unwind = append(unwind, arm.OperationIDs...)
	}
	s.mu.Unlock()

	sort.Slice(unwind, func(i, j int) bool { return unwind[i] > unwind[j] })
	for _, operationID := range unwind {
		if _, err := s.workspaces.UndoForced(ctx, caller, operationID); err != nil {
			return Experiment{}, fmt.Errorf("experiment: unwind operation %s: %w", operationID, err)
		}
	}

	s.mu.Lock()
	experiment.Status = StatusPromoted
	experiment.WinnerID = armID
	finished := s.clock.Now()
	experiment.FinishedAt = &finished
	s.mu.Unlock()
	return cloneExperiment(*experiment), nil
}

func (s *Service) Get(ctx context.Context, caller access.Caller, experimentID string) (Experiment, error) {
	if err := authorize(ctx, caller); err != nil {
		return Experiment{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	experiment, ok := s.experiments[experimentID]
	if !ok {
		return Experiment{}, fmt.Errorf("%w: experiment %s", ErrNotFound, experimentID)
	}
	return cloneExperiment(*experiment), nil
}

func (s *Service) List(ctx context.Context, caller access.Caller) ([]Experiment, error) {
	if err := authorize(ctx, caller); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Experiment, 0, len(s.order))
	for _, experimentID := range s.order {
		if experiment, ok := s.experiments[experimentID]; ok {
			out = append(out, cloneExperiment(*experiment))
		}
	}
	return out, nil
}

func cloneExperiment(in Experiment) Experiment {
	out := in
	out.Arms = make([]Arm, len(in.Arms))
	for i, arm := range in.Arms {
		out.Arms[i] = arm
		out.Arms[i].OperationIDs = append([]string(nil), arm.OperationIDs...)
	}
	if in.FinishedAt != nil {
		finishedAt := *in.FinishedAt
		out.FinishedAt = &finishedAt
	}
	return out
}
