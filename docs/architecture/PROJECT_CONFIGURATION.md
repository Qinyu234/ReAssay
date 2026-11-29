# Project and Configuration Contract

Status: module 3 implementation contract. Read `FOUNDATION.md` and
`WORKSPACE.md` first.

## 1. Project service

Project is a reusable ordered collection of Workspace references. It does not
own, copy, move, or delete Workspace contents.

```go
type ProjectInput struct {
    Name        string
    Description string
}

type Member struct {
    WorkspaceID string `json:"workspace_id"`
    Available   bool   `json:"available"`
    Name        string `json:"name,omitempty"`
}

type Project struct {
    ID           string    `json:"id"`
    Name         string    `json:"name"`
    Description  string    `json:"description,omitempty"`
    WorkspaceIDs []string  `json:"workspace_ids"`
    CreatedAt    clock.Timestamp `json:"created_at"`
    UpdatedAt    clock.Timestamp `json:"updated_at"`
}

type ProjectView struct {
    Project
    Members []Member `json:"members"`
}

type Service struct { /* private */ }

func New(st *store.Store, workspaces *workspace.Service) (*Service, error)
func (s *Service) Create(ctx context.Context, caller access.Caller, in ProjectInput) (Project, error)
func (s *Service) Get(ctx context.Context, caller access.Caller, projectID string) (ProjectView, error)
func (s *Service) List(ctx context.Context, caller access.Caller) ([]Project, error)
func (s *Service) Update(ctx context.Context, caller access.Caller, projectID string, in ProjectInput) (Project, error)
func (s *Service) AddMember(ctx context.Context, caller access.Caller, projectID, workspaceID string, position int) (ProjectView, error)
func (s *Service) RemoveMember(ctx context.Context, caller access.Caller, projectID, workspaceID string) (ProjectView, error)
```

- Foundation authorization is owner/admin for Project operations. Requiring a
  broader permission framework before multi-user policy exists is out of scope.
- `position < 0` appends. Otherwise it must be within `[0, len]`.
- Workspace IDs are unique within a Project.
- `AddMember` resolves the Workspace through the trusted `workspace.Resolve`
  method. A missing Workspace is `ErrNotFound`; it is never created implicitly.
- `Get` reports each reference as available or unavailable. Unavailable members
  remain in the ordered list.
- Membership never changes the caller's Workspace grants.
- Journal aggregate type is `project`; event kinds are `project.created`,
  `project.updated`, `project.member_added`, and `project.member_removed`.
- Replay reconstructs current metadata and ordered membership without exposing
  mutable journal records.

Errors: `ErrNotFound`, `ErrForbidden`, `ErrInvalidInput`, `ErrConflict`.

## 2. Configuration service

A Configuration has a stable identity and immutable numbered revisions. Secrets
are represented only by environment-variable names.

```go
type ProviderSettings struct {
    Provider    string   `json:"provider"` // mock | openai
    BaseURL     string   `json:"base_url,omitempty"`
    Model       string   `json:"model"`
    APIKeyEnv   string   `json:"api_key_env,omitempty"`
    Temperature *float64 `json:"temperature,omitempty"`
    MaxTokens   *int     `json:"max_tokens,omitempty"`
}

type ToolPolicy struct {
    AllowWorkspaceTools bool `json:"allow_workspace_tools"`
    MaxToolRounds       int  `json:"max_tool_rounds"`
}

type RevisionInput struct {
    SystemPrompt string            `json:"system_prompt,omitempty"`
    Provider     ProviderSettings  `json:"provider"`
    Tools        ToolPolicy        `json:"tools"`
    Extensions   map[string]string `json:"extensions,omitempty"`
}

type Revision struct {
    Number      int              `json:"number"`
    SystemPrompt string          `json:"system_prompt,omitempty"`
    Provider     ProviderSettings `json:"provider"`
    Tools        ToolPolicy       `json:"tools"`
    Extensions   map[string]string `json:"extensions,omitempty"`
    CreatedAt    clock.Timestamp  `json:"created_at"`
}

type Configuration struct {
    ID        string     `json:"id"`
    Name      string     `json:"name"`
    CreatedAt clock.Timestamp `json:"created_at"`
    Revisions []Revision `json:"revisions"`
}

type Service struct { /* private */ }

func New(st *store.Store) (*Service, error)
func (s *Service) Create(ctx context.Context, caller access.Caller, name string, initial RevisionInput) (Configuration, error)
func (s *Service) Get(ctx context.Context, caller access.Caller, configurationID string) (Configuration, error)
func (s *Service) List(ctx context.Context, caller access.Caller) ([]Configuration, error)
func (s *Service) AddRevision(ctx context.Context, caller access.Caller, configurationID string, in RevisionInput) (Configuration, error)
func (s *Service) ResolveRevision(ctx context.Context, caller access.Caller, configurationID string, number int) (Revision, error)
```

- Foundation authorization is owner/admin.
- Names and descriptions are trimmed; a name must be nonempty and at most 120
  characters, and a description at most 2000 characters. Replay requires
  `prj_` project IDs and `ws_` member IDs.
- A Configuration must be created with revision 1. Later revisions are contiguous.
- Existing revisions are immutable. There is no update or delete operation.
- Provider is `mock` or `openai`. `mock` needs no URL or key. `openai` requires a
  model, an HTTPS base URL (except loopback HTTP URLs used for local gateways),
  and a nonempty `APIKeyEnv`. Base URLs must not contain a query or fragment.
- For `openai`, `APIKeyEnv` must be a conventional environment-variable name;
  for `mock` it is optional. Its value is never read, persisted, returned, or
  logged by this service.
- Temperature, when present, must be finite and in `[0, 2]`. Max tokens, when
  present, must be in `[1, 1000000]`.
- Tool rounds are in `[0, 16]`. Workspace tools cannot be enabled with zero rounds.
- Extension settings are bounded to 64 entries, 64-character keys, and 4 KiB per
  value. They contain no credentials. Reject keys containing `key`, `secret`,
  `token`, `password`, `passwd`, or `credential`, and values with common API-key
  prefixes such as `sk-`, `pk-`, `ghp_`, `gho_`, `github_pat_`, `xoxb-`, `xoxp-`.
- Services sharing one `*store.Store` serialize state reload, revision-number
  calculation, append, and publication with a store-scoped lock. Distinct stores
  remain independent.
- Journal aggregate type is `configuration`; event kinds are
  `configuration.created` and `configuration.revision_added`.
- Replay must deep-copy maps and slices before returning them.

Errors: `ErrNotFound`, `ErrForbidden`, `ErrInvalidInput`.

## 3. Required tests

Project:

- create/get/list/update; authorization; invalid names;
- ordered membership, insertion positions, duplicate rejection, removal;
- missing Workspace rejection and unavailable reporting after a Workspace is no
  longer resolvable;
- replay after restart; membership never changes caller access;
- concurrent member changes preserve a deterministic order.

Configuration:

- create with revision 1 and append contiguous immutable revisions;
- all provider, URL, key-name, temperature, token, tool, and extension bounds;
- secrets supplied as values are rejected rather than silently persisted;
- resolve exact revision and reject unknown revision;
- replay and defensive copies; no update/delete surface;
- concurrent revision appends produce unique contiguous numbers.
