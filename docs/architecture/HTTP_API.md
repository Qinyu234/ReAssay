# HTTP API Contract

Status: module 5 implementation contract. The HTTP layer is transport only.
Business rules remain in application services.

## 1. Server

```go
type Options struct {
    Store         *store.Store
    Workspaces    *workspace.Service
    Projects      *project.Service
    Configurations *configuration.Service
    Sessions      *session.Service
    Token           string
    Version         string
    TurnRunDeadline time.Duration
}

type Server struct { /* private */ }
func New(in Options) (*Server, error)
func (s *Server) Handler() http.Handler
```

- Default bind address is chosen by `cmd/reassay`, not this package.
- `Handler` validates `Host`. Allowed hosts are `127.0.0.1:<port>`,
  `localhost:<port>`, and `[::1]:<port>`, plus the same names without a port.
  Anything else is rejected before routing.
- `/api/*` requires `Authorization: Bearer <token>` or `X-ReAssay-Token: <token>`.
  Token comparison is constant-time.
- `/`, `/index.html`, and embedded same-origin `.js`/`.css` assets are served
  without authentication. The server replaces `__REASSAY_TOKEN__` in
  `index.html` with the local token. Remote listeners are outside the
  foundation release.
- Security headers: `Content-Security-Policy` with `default-src 'self'`,
  `script-src 'self'`, `style-src 'self'`, `connect-src 'self'`,
  `img-src 'self' data:`, `object-src 'none'`, `base-uri 'none'`,
  `frame-ancestors 'none'`; plus `X-Content-Type-Options: nosniff` and
  `Referrer-Policy: no-referrer`.
- JSON request bodies are limited to 1 MiB. Unknown fields are rejected. Trailing
  JSON values are rejected.
- Successful writes return 200 or 201. Validation is 400, authentication 401,
  authorization 403, missing resource 404, conflict/stale 409, payload too large
  413, internal failure 500.
- Errors never include host paths, journal paths, backup paths, tokens, provider
  credentials, or raw provider response bodies.

## 2. JSON envelopes

```json
{ "error": { "code": "invalid_input", "message": "Human-readable summary" } }
```

Domain sentinel errors map to stable codes:

| Code | HTTP |
|---|---|
| `invalid_input` | 400 |
| `invalid_command` | 400 |
| `path_unsafe` | 400 |
| `too_large` | 413 |
| `unauthorized` | 401 |
| `forbidden` | 403 |
| `not_found` | 404 |
| `conflict` | 409 |
| `stale` | 409 |
| `archived` | 409 |
| `send_active` | 409 |
| `internal` | 500 |

## 3. Routes

### System

- `GET /api/health` -> `{status:"ok", version, time}`
- `GET /api/system` -> `{version, token_required:true}`. Data-directory
  diagnostics stay in the CLI and are not exposed over HTTP.

### Workspaces

- `GET /api/workspaces` -> `{"items":[Workspace]}`
- `POST /api/workspaces` body `{name,root}` -> 201 `Workspace`
- `GET /api/workspaces/{id}` -> `Workspace`
- `POST /api/workspaces/{id}/operations` body `{source}` -> `Operation`
- `GET /api/workspaces/{id}/operations?limit=50` -> `{"items":[Operation]}`
- `GET /api/operations/{id}` -> `Operation`
- `POST /api/operations/{id}/undo` -> new undo `Operation`

### Projects

- `GET /api/projects` -> `{"items":[Project]}`
- `POST /api/projects` body `{name,description}` -> 201 `Project`
- `GET /api/projects/{id}` -> `ProjectView`
- `PATCH /api/projects/{id}` body `{name,description}` -> `Project`
- `POST /api/projects/{id}/members` body `{workspace_id,position}` -> `ProjectView`
- `DELETE /api/projects/{id}/members/{workspace_id}` -> `ProjectView`

### Configurations

- `GET /api/configurations` -> `{"items":[Configuration]}`
- `POST /api/configurations` body `{name,revision:RevisionInput}` -> 201 `Configuration`
- `GET /api/configurations/{id}` -> `Configuration`
- `POST /api/configurations/{id}/revisions` body `RevisionInput` -> `Configuration`

### Sessions

- `GET /api/sessions` -> `{"items":[Session]}`
- `POST /api/sessions` body `{title,project_id,workspace_id}` -> 201 `Session`
- `GET /api/sessions/{id}` -> `Session`
- `GET /api/sessions/{id}/events?after=0&limit=100` -> `SessionView`
- `GET /api/sessions/{id}/grep?q=text&limit=100` -> `{"items":[Match]}`
- `POST /api/sessions/{id}/append` body `{expected_seq,kind,content}` -> `Event`
- `POST /api/sessions/{id}/send` body
  `{expected_seq,idempotency_key,configuration_id,configuration_revision,workspace_id,content}`
  -> `Turn`
- `POST /api/sessions/{id}/archive` -> `Session`

IDs in paths are validated by the owning service. Query limits are bounded even
if a handler forgets to do so.

## 4. Authentication context

The middleware constructs `access.Owner("local-owner")` after token validation
and stores it in the request context. Handlers retrieve it with a private helper.
There is no header-controlled principal or grant in the foundation release.

## 5. Static assets

The root `web` Go package embeds `index.html`, split CSS files, and JavaScript
generated from the TypeScript source. The API package imports that package and
serves only known embedded asset names. No runtime working directory, npm
runtime, or external CDN is required.

## 6. Timeouts and minimal assets

- `Options.TurnRunDeadline` defaults to `120s` when zero. The send handler wraps
  the request context with this deadline before calling `session.Send`. On
  expiry, the authoritative failure comes from the recorded Turn
  (`delivery_unknown` or `cancelled`) and the response is structured JSON, never
  a dropped connection or generic 500.
- `http.Server.WriteTimeout` is owned by `cmd/reassay`, defaults to `150s`, and
  must be at least `TurnRunDeadline + 30s` so the handler can commit the failure
  event and write a response. The API package does not create the listener.
- Module 5 created the minimal root `web` Go package required for embedding and
  token placeholder replacement. Module 6 owns the split visual system and
  interaction modules; module 5 must not implement the full workbench UI.

## 7. Required tests

- Host validation, including missing/rebound hosts and IPv6 forms.
- Missing/wrong token, Bearer and header token acceptance, constant-time behavior
  is implemented with `subtle.ConstantTimeCompare`.
- Strict JSON: unknown fields, trailing values, wrong types, oversized bodies.
- Every route's success and domain-error status mapping.
- No secret/path leakage in error responses.
- Static asset serving, token placeholder replacement, CSP and no-sniff headers.
- Session send timeout maps to a recorded delivery-unknown Turn, not a generic
  500 that hides the authoritative event.
