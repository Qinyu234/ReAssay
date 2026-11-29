# Module 01: `journal`, `access`, and `secret`

Code packages: `internal/journal` (`clock`, `id`, `store`), `internal/access`, `internal/secret`.
Host boundary: Native Operating System (`os.Root`, POSIX `0600`, Windows protected DACL, OS Keyring / Windows DPAPI).

---

## 1. `internal/journal` (HLC, Prefixed IDs, Append-Only Store)

### 1.1 Responsibilities
- Assign monotonic Hybrid Logical Clock (`HLC`) timestamps (`wall_ms`, `counter`, `node`) and prefixed random IDs (`ws_`, `prj_`, `cfg_`, `rev_`, `sec_`, `ses_`, `evt_`, `op_`, `atm_`, `turn_`, `exp_`).
- Persist all authoritative domain events in a single append-only NDJSON file (`.reassay/events.jsonl`) guarded by an exclusive process lock (`.reassay/journal.lock`).

### 1.2 Data & API Contract
```go
type Timestamp struct {
    WallMS  int64  `json:"wall_ms"`
    Counter uint32 `json:"counter"`
    Node    string `json:"node"`
}

type Record struct {
    Seq           uint64          `json:"seq"`
    Timestamp     Timestamp       `json:"timestamp"`
    Kind          string          `json:"kind"`
    AggregateType string          `json:"aggregate_type"`
    AggregateID   string          `json:"aggregate_id"`
    Payload       json.RawMessage `json:"payload"`
}

func Open(dataDir string) (*Store, error)
func (s *Store) Append(ctx context.Context, kind, aggType, aggID string, payload any) (Record, error)
func (s *Store) Replay(fn func(Record) error) error
func (s *Store) Close() error
```

### 1.3 Invariants
- `Seq` starts at `1` and increments contiguously; `fsync` completes before `Append` returns.
- Short writes, `fsync` errors, or HLC saturation transition `Store` to a sticky `ErrFailed` state that rejects all future appends.
- Truncated lines, missing timestamp fields, or duplicate JSON keys fail closed on `Open`.

---

## 2. `internal/access` (Copied Permission System)

### 2.1 Copied Sources
Directly copies **AWS IAM / OpenAI Codex Sandbox** (`Explicit Deny > Circuit Breaker > Explicit Allow > Ask > Default Deny`), **Kubernetes RBAC** (resource + verb binding), and **Claude Code / OS `os.Root`** (critical-path circuit breakers).

### 2.2 Data & API Contract
```go
type Effect uint8 // Deny | Allow | Ask

type Verb string // read | write | exec_tool | send | archive | use_secret | admin

type Rule struct {
    Effect       Effect   `json:"effect"`
    ResourceType string   `json:"resource_type"` // workspace | session | configuration | project | experiment | secret
    ResourceID   string   `json:"resource_id"`   // exact ID or "*"
    Verbs        []Verb   `json:"verbs"`
    PathGlobs    []string `json:"path_globs,omitempty"` // canonical forward-slash globs
}

type Caller struct {
    Subject string `json:"subject"`
    Admin   bool   `json:"admin"`
    Rules   []Rule `json:"rules"`
}

func Evaluate(caller Caller, resType, resID string, verb Verb, relPath string) error
```

### 2.3 Invariants & Anti-Exponential Complexity Rule
1. **Deny-Wins Precedence**:
   - Step 1: Hardcoded OS **Circuit Breakers** unconditionally deny any `write` or `exec_tool` targeting `.git/config`, `.git/hooks/**`, `.reassay/**`, `.env*`, or symlinks/reparse points, even for `Admin`.
   - Step 2: Any matching `Deny` rule returns `ErrForbidden`.
   - Step 3: Matching `Allow` rule permits; `Ask` returns `ErrEscalationRequired`; otherwise `Default Deny` (`ErrForbidden`).
2. **Linear-Time Glob Matching (`O(N)` Guaranteed, Zero Backtracking)**:
   - `PathGlobs` MUST NOT compile globs into backtracking regular expressions.
   - Matching uses a segment-by-segment linear two-pointer / trie algorithm where `*` matches within one path segment and `**` matches zero or more whole segments in `O(|path_segments|)` time and `O(1)` auxiliary space.
   - Pattern length is capped at `<= 256` bytes and `<= 16` segments.

---

## 3. `internal/secret` (Copied K8s `Secret` + n8n `Credentials`)

### 3.1 Copied Sources
Directly copies **Kubernetes `Secret` (`secretKeyRef`)** and **n8n `Credentials`**: secrets live in an isolated encrypted vault, are write-only to callers, referenced via `SecretRef`, and resolved just-in-time at provider egress.

### 3.2 Data & API Contract
```go
type SecretRef struct {
    Name string `json:"name"`
    Key  string `json:"key"`
}

type SecretMeta struct {
    ID           string          `json:"id"`            // sec_...
    Name         string          `json:"name"`          // unique logical name, e.g. "openai-prod"
    ProviderType string          `json:"provider_type"` // openai | anthropic | custom
    Keys         []string        `json:"keys"`          // e.g. ["api_key"] — key names only, NEVER values
    AllowedHosts []string        `json:"allowed_hosts"` // exact host or "*.openai.com"
    UpdatedAt    clock.Timestamp `json:"updated_at"`
}

func OpenVault(dataDir string) (*Vault, error)
func (v *Vault) Put(ctx context.Context, caller access.Caller, name, providerType string, allowedHosts []string, kv map[string]string) (SecretMeta, error)
func (v *Vault) List(ctx context.Context, caller access.Caller) ([]SecretMeta, error)
func (v *Vault) Delete(ctx context.Context, caller access.Caller, name string) error
func (v *Vault) ResolveForEgress(ctx context.Context, caller access.Caller, ref SecretRef, targetURL string) (string, error)
```

### 3.3 Invariants
- **Storage**: Stored in `.reassay/secrets.enc` encrypted with AES-256-GCM; master key is sealed by OS Keyring / Windows DPAPI (with `env:<VAR_NAME>` read-only fallback for headless CI).
- **Write-Only**: `Put` writes/rotates encrypted values; `List` returns `SecretMeta` only. No public method returns plaintext except `ResolveForEgress`.
- **Egress Host Pinning**: `ResolveForEgress` checks `use_secret` permission AND verifies `targetURL`'s host matches `AllowedHosts` before returning the decrypted secret in memory.

---

## 4. Acceptance Criteria & Behavioral Tests

- **[B-01] Journal Crash & Fsync Fail-Closed**: Inject short write / `fsync` error $\rightarrow$ `Append` fails and all subsequent appends return `ErrFailed`; restart on truncated JSONL fails closed.
- **[B-02] Deny-Wins & Circuit Breaker**: Grant caller `Allow *` on Workspace $\rightarrow$ attempts to write `.git/hooks/pre-commit`, `.reassay/events.jsonl`, or `.env.local` still fail with `ErrForbidden`.
- **[B-03] Anti-ReDoS Path Glob**: Feed pathological glob `a/**/**/**/**/b` against a 16-level deep path repeated 10,000 times $\rightarrow$ completes in `< 5ms` with linear step count.
- **[B-04] Secret Write-Only & Host Exfiltration Block**: `Put` secret `"openai-prod"` with `AllowedHosts: ["api.openai.com"]` $\rightarrow$ `List` and journal contain zero plaintext bytes; `ResolveForEgress` to `https://evil.example.com/v1` fails with `ErrForbidden`.
