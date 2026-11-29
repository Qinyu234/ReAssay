package experiment

import (
	"errors"

	"reassay/internal/alt/kernel/clock"
)

var (
	ErrNotFound     = errors.New("experiment: not found")
	ErrForbidden    = errors.New("experiment: forbidden")
	ErrInvalidInput = errors.New("experiment: invalid input")
	ErrConflict     = errors.New("experiment: conflict")
)

type ExperimentArm struct {
	Name                  string `json:"name"`
	ConfigurationID       string `json:"configuration_id"`
	ConfigurationRevision int    `json:"configuration_revision"`
	Command               string `json:"command,omitempty"`
}

type ExperimentTask struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	WorkspaceID    string `json:"workspace_id"`
	Prompt         string `json:"prompt"`
	SeedSource     string `json:"seed_source,omitempty"`
	ExpectedSHA256 string `json:"expected_sha256,omitempty"`
}

type CreateInput struct {
	Name        string           `json:"name"`
	Description string           `json:"description,omitempty"`
	ProjectID   string           `json:"project_id"`
	Arms        []ExperimentArm  `json:"arms"`
	Tasks       []ExperimentTask `json:"tasks"`
}

type ExperimentRun struct {
	ArmName      string   `json:"arm_name"`
	TaskID       string   `json:"task_id"`
	SessionID    string   `json:"session_id,omitempty"`
	OperationIDs []string `json:"operation_ids"`
	Status       string   `json:"status"`
	TraceID      string   `json:"trace_id,omitempty"`
	LatencyMS    int64    `json:"latency_ms"`
	Verdict      string   `json:"verdict"`
	Message      string   `json:"message,omitempty"`
}

type Experiment struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description,omitempty"`
	ProjectID   string           `json:"project_id"`
	Arms        []ExperimentArm  `json:"arms"`
	Tasks       []ExperimentTask `json:"tasks"`
	Runs        []ExperimentRun  `json:"runs"`
	State       string           `json:"state"`
	CreatedAt   clock.Timestamp  `json:"created_at"`
	UpdatedAt   clock.Timestamp  `json:"updated_at"`
}

type experimentProjection struct {
	Experiments map[string]Experiment `json:"experiments"`
	Order       []string              `json:"order"`
}

type experimentEventPayload struct {
	Experiment Experiment `json:"experiment"`
}
