# Module 01 (Kernel Base): `journal`, `access`, and `secret`

> **Status: FROZEN BASELINE (`docs/FROZEN.lock`)** — Global invariants in [`docs/README.md`](../README.md) apply. Section 2.2 holds **`[OPEN-01]`**.

Code packages: `internal/kernel/journal`, `internal/kernel/access`, `internal/kernel/secret`.

---

## 1. `internal/kernel/journal` (HLC, Prefixed IDs, Append-Only Ledger)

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
func (s *Store) PurgeWithPledge(ctx context.Context, receipt access.BreakGlassReceipt) (Record, error)
func (s *Store) Close() error
```
- Exclusive lock `.reassay/journal.lock`; `Seq` starts at `1`; `fsync` before ack; short writes or HLC saturation set sticky `ErrFailed`.

---

## 2. `internal/kernel/access` (Return Contract, Typed Pledge, & `[OPEN-01]`)

### 2.1 Four-State Return Contract & Typed Pledge Break-Glass
```go
type OutcomeKind string

const (
    OutcomeApplied          OutcomeKind = "applied"            // committed with InverseWitness
    OutcomeDenied           OutcomeKind = "denied"             // blocked at compile/preflight; ZERO host mutation
    OutcomePendingPledge    OutcomeKind = "pending_pledge"     // touches History/Kernel Guard; ZERO mutation, returns PledgeChallenge
    OutcomeHaltedByConflict OutcomeKind = "halted_by_conflict" // SSI Read-Set diverged; Pivot halted & reversible prefix unwound
)

type PledgeChallenge struct {
    ChallengeID     string `json:"challenge_id"`
    TargetAction    string `json:"target_action"`      // purge_tape | purge_journal | unlock_kernel | force_purge_quarantine
    TargetID        string `json:"target_id"`
    PledgePrompt    string `json:"pledge_prompt"`      // exact risk sentence the human must type by hand (paste disabled)
    IssuedAtMS      int64  `json:"issued_at_ms"`
    MinTypingTimeMS int64  `json:"min_typing_time_ms"` // default 3000ms
    ExpiresAtMS     int64  `json:"expires_at_ms"`      // default +60000ms
}

type BreakGlassReceipt struct {
    ChallengeID  string    `json:"challenge_id"`
    TargetAction string    `json:"target_action"`
    TargetID     string    `json:"target_id"`
    VerifiedAt   Timestamp `json:"verified_at"`
}

type Decision struct {
    Outcome    OutcomeKind      `json:"outcome"`
    ReasonCode string           `json:"reason_code,omitempty"`
    Challenge  *PledgeChallenge `json:"challenge,omitempty"`
}

func IssuePledgeChallenge(action, targetID, impactSummary string) PledgeChallenge
func VerifyTypedPledge(ch PledgeChallenge, typedText string, typingElapsedMS, nowMS int64, isHumanChannel bool) (BreakGlassReceipt, error)
func MatchPathGlobLinear(pattern, relPath string) bool // O(|segments|) two-pointer matcher; len <= 256B, <= 16 segments
```

### 2.2 Open Research Issue `[OPEN-01]`
- **Scope**: Settle how `Read`, `Write`, `History & Kernel Guard`, and `Compile & Exec` authority binds to registered tools/configurations at registration/compile time so service APIs never thread `caller` permission structs across calls.

---

## 3. `internal/kernel/secret` (K8s `Secret` + n8n `Credentials` Vault)

```go
type SecretRef struct {
    Name string `json:"name"`
    Key  string `json:"key"`
}

type SecretMeta struct {
    ID           string    `json:"id"`            // sec_...
    Name         string    `json:"name"`
    ProviderType string    `json:"provider_type"` // openai | anthropic | custom
    Keys         []string  `json:"keys"`          // key names only, NEVER values
    AllowedHosts []string  `json:"allowed_hosts"` // e.g. ["api.openai.com"]
    UpdatedAt    Timestamp `json:"updated_at"`
}

func OpenVault(dataDir string) (*Vault, error)
func (v *Vault) Put(ctx context.Context, name, providerType string, allowedHosts []string, kv map[string]string) (SecretMeta, error)
func (v *Vault) List(ctx context.Context) ([]SecretMeta, error)
func (v *Vault) Delete(ctx context.Context, name string) error
func (v *Vault) ResolveForEgress(ctx context.Context, ref SecretRef, targetURL string) (string, error)
```
- Behavioral tests: **`[B-01]`..`[B-04]`** in [`ROADMAP.md`](../../ROADMAP.md).
