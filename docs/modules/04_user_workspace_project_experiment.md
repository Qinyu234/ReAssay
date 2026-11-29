# Module 04 (User Space Objects 4, 5, 6): `Workspace`, `Project`, & `Experiment`

> **Status: FROZEN BASELINE (`docs/FROZEN.lock`)** — User ends of Axis 1 (`Edit`), Axis 2 (`Brief`), and Axis 3 (`Assay`). Global invariants in [`docs/README.md`](../README.md) apply.

Code packages: `internal/user/workspace`, `internal/user/project`, `internal/user/experiment`.

---

## 1. Object 4: `Workspace` (`internal/user/workspace` — User End of `Edit`)

Hosts `File(system)` as the mandatory built-in baseline (`kind: "filesystem"`), plus privilege-stripped application adapters (`browser`, `blender`). Coordinates SSI Read-Set validation (`BoundarySeq` + `PathState.SHA256`), Saga Pivot barriers (`irreversible_wait_limit = 5s`), file comments, and compiler static analysis for the `Edit` 3-column HTML Reader:

```go
type FileComment struct {
    ID        string            `json:"id"`
    RelPath   string            `json:"rel_path"`
    Line      int               `json:"line"`
    Author    string            `json:"author"` // human | agent
    Body      string            `json:"body"`
    CreatedAt journal.Timestamp `json:"created_at"`
}

type ReaderDocument struct {
    RelPath   string                  `json:"rel_path"`
    Analysis  filesystem.FileAnalysis `json:"analysis"`  // Left hard-links + Right compiler symbols/xrefs
    Traceback []AtomTrace             `json:"traceback"` // Center per-file operation timeline
    Comments  []FileComment           `json:"comments"`  // Right marginalia comments
}

func New(st *journal.Store) (*Service, error)
func (s *Service) Register(ctx context.Context, name, kind, locator string) (Workspace, error)
func (s *Service) Execute(ctx context.Context, wsID, language, script string) (OpResult, error)
func (s *Service) Undo(ctx context.Context, opID string) (OpResult, error)
func (s *Service) InspectReader(ctx context.Context, wsID, relPath string) (ReaderDocument, error)
func (s *Service) AddComment(ctx context.Context, wsID, relPath string, line int, author, body string) (FileComment, error)
```

---

## 2. Object 5: `Project` (`internal/user/project` — User End of `Brief`)

Organizes Vibe-era user `Session`s (`ses_...`), `0..N` optional and migratable `Workspace` references, and the active `Workflow` (`Configuration` revision) promoted from `Assay`:

```go
type ProjectView struct {
    ID                    string            `json:"id"` // prj_...
    Name                  string            `json:"name"`
    Description           string            `json:"description,omitempty"`
    Members               []WorkspaceMember `json:"members"`                 // 0..N ordered Workspaces
    SessionIDs            []string          `json:"session_ids"`             // user-space Sessions
    ActiveConfigurationID string            `json:"active_configuration_id"` // active Workflow config
    ActiveRevision        int               `json:"active_revision"`
}

func New(st *journal.Store, ws *workspace.Service, cfg *configuration.Service) (*Service, error)
func (s *Service) Create(ctx context.Context, name, desc string) (ProjectView, error)
func (s *Service) AttachSession(ctx context.Context, prjID, sesID string) (ProjectView, error)
func (s *Service) AddWorkspace(ctx context.Context, prjID, wsID string, pos int) (ProjectView, error)
func (s *Service) MigrateWorkspace(ctx context.Context, prjID, fromWSID, toWSID string) (ProjectView, error)
func (s *Service) RemoveWorkspace(ctx context.Context, prjID, wsID string) (ProjectView, error)
func (s *Service) ReplaceWorkflow(ctx context.Context, prjID, cfgID string, rev int) (ProjectView, error)
func (s *Service) Get(ctx context.Context, prjID string) (ProjectView, error)
```

---

## 3. Object 6: `Experiment` (`internal/user/experiment` — User End of `Assay`)

Evaluates candidate `Workflow` (`Configuration` revision) Arms across pure-`Session` or `Workspace`-backed tasks. Between Workspace-mutating arms, unwinds all committed `OperationIDs` in strict reverse commit order (`op_k -> ... -> op_1`) back to the initial `SHA256` tree digest, and supports one-click `PromoteWinningArm` (`Replace` in `Assay`):

```go
func New(st *journal.Store, prj *project.Service, ws *workspace.Service, cfg *configuration.Service, tapes *tape.Service) (*Service, error)
func (s *Service) Create(ctx context.Context, in CreateInput) (Experiment, error)
func (s *Service) Run(ctx context.Context, expID string) (Experiment, error)
func (s *Service) PromoteArm(ctx context.Context, expID, armName string) (project.ProjectView, error) // calls Project.ReplaceWorkflow
```
- Behavioral tests: **`[B-15]`..`[B-17]`** in [`ROADMAP.md`](../../ROADMAP.md).
