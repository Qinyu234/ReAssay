package access

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Permission uint8

const (
	None Permission = iota
	Read
	Write
)

func (p Permission) Valid() bool {
	return p <= Write
}

type Caller struct {
	ID         string                  `json:"id,omitempty"`
	Subject    string                  `json:"subject,omitempty"`
	Admin      bool                    `json:"admin"`
	Rules      []Rule                  `json:"rules,omitempty"`
	Channel    string                  `json:"channel,omitempty"`
	Workspaces map[string]Permission   `json:"workspaces,omitempty"`
	Sessions   map[string]Permission   `json:"sessions,omitempty"`
}

func Owner(subject string) Caller {
	if subject == "" {
		subject = "local-owner"
	}
	return Caller{ID: subject, Subject: subject, Admin: true, Channel: "human"}
}

func (c Caller) Name() string {
	if c.ID != "" {
		return c.ID
	}
	return c.Subject
}

func (c Caller) CanWorkspace(workspaceID string, required Permission) bool {
	if !authorizable(required) {
		return false
	}
	if c.Admin {
		return true
	}
	return permits(c.Workspaces[workspaceID], required)
}

func (c Caller) CanSession(sessionID string, required Permission) bool {
	if !authorizable(required) {
		return false
	}
	if c.Admin {
		return true
	}
	return permits(c.Sessions[sessionID], required)
}

func authorizable(required Permission) bool {
	return required == Read || required == Write
}

func permits(grant, required Permission) bool {
	return grant == Write || grant == required
}

type Outcome string

const (
	OutcomeAllowed   Outcome = "allowed"
	OutcomeDenied    Outcome = "denied"
	OutcomeHalted    Outcome = "halted"
	OutcomeEscalated Outcome = "escalated"
)

type Decision struct {
	Outcome    Outcome          `json:"outcome"`
	Reason     string           `json:"reason,omitempty"`
	ReasonCode string           `json:"reason_code,omitempty"`
	Receipt    string           `json:"receipt,omitempty"`
	Challenge  *PledgeChallenge `json:"challenge,omitempty"`
}

func (d Decision) Allowed() bool { return d.Outcome == OutcomeAllowed }

func (d Decision) Err() error {
	if d.Allowed() {
		return nil
	}
	return errors.New("access: " + string(d.Outcome) + ": " + d.Reason)
}

type Verb string

const (
	VerbList       Verb = "list"
	VerbRead       Verb = "read"
	VerbWrite      Verb = "write"
	VerbExecute    Verb = "execute"
	VerbUndo       Verb = "undo"
	VerbAdmin      Verb = "admin"
	VerbBreakGlass Verb = "break_glass"
)

var verbRegistry = map[Verb]Permission{
	VerbList:       Read,
	VerbRead:       Read,
	VerbWrite:      Write,
	VerbExecute:    Write,
	VerbUndo:       Write,
	VerbAdmin:      Write,
	VerbBreakGlass: Write,
}

func Registered(v Verb) bool {
	_, ok := verbRegistry[v]
	return ok
}

func Verbs() []Verb {
	out := make([]Verb, 0, len(verbRegistry))
	for v := range verbRegistry {
		out = append(out, v)
	}
	return out
}

func (c Caller) Decide(v Verb, path string) Decision {
	required, ok := verbRegistry[v]
	if !ok {
		return Decision{Outcome: OutcomeDenied, Reason: "unregistered verb"}
	}
	if v == VerbAdmin || v == VerbBreakGlass {
		if !c.Admin {
			return Decision{Outcome: OutcomeDenied, Reason: "admin capability required"}
		}
	}
	if !c.Admin && !authorizable(required) {
		return Decision{Outcome: OutcomeDenied, Reason: "verb is not authorizable"}
	}
	if verdict := PathDecision(path); verdict.Outcome != OutcomeAllowed {
		return verdict
	}
	return Decision{Outcome: OutcomeAllowed, Reason: "authorized"}
}

func (c Caller) Authorize(v Verb, path string) error {
	return c.Decide(v, path).Err()
}

func PathDecision(path string) Decision {
	if UnsafePath(path) {
		return Decision{Outcome: OutcomeDenied, Reason: "path is outside the writable surface"}
	}
	return Decision{Outcome: OutcomeAllowed, Reason: "path is safe"}
}

func GuardPath(path string) bool {
	return !UnsafePath(path)
}

func UnsafePath(path string) bool {
	if path == "" {
		return true
	}
	normalized := strings.ReplaceAll(path, "\\", "/")
	normalized = strings.TrimPrefix(normalized, "./")
	lower := strings.ToLower(normalized)
	for {
		prev := lower
		lower = strings.ReplaceAll(lower, "/./", "/")
		lower = strings.TrimPrefix(lower, "./")
		if lower == prev {
			break
		}
	}
	if strings.HasPrefix(lower, "/") || strings.Contains(lower, ":") || strings.ContainsRune(lower, 0) {
		return true
	}
	for _, component := range strings.Split(lower, "/") {
		if component == "" || component == "." || component == ".." {
			return true
		}
	}
	if lower == ".reassay" || strings.HasPrefix(lower, ".reassay/") {
		return true
	}
	if lower == ".git" || lower == ".git/config" || strings.HasPrefix(lower, ".git/hooks/") {
		return true
	}
	firstComponent := lower
	if index := strings.IndexByte(firstComponent, '/'); index >= 0 {
		firstComponent = firstComponent[:index]
	}
	if strings.HasPrefix(firstComponent, ".env") {
		return true
	}
	if !filepath.IsLocal(filepath.FromSlash(normalized)) {
		return true
	}
	return false
}

const PledgePhrase = "I understand this action is irreversible and I am typing it myself."

type PledgeKind string

const (
	PledgeTyped        PledgeKind = "typed"
	PledgeTypo         PledgeKind = "typo"
	PledgeModelChannel PledgeKind = "model_channel"
	PledgeInstantPaste PledgeKind = "instant_paste"
)

type Pledge struct {
	Text     string
	Kind     PledgeKind
	Channel  string
	Typed    bool
	Duration time.Duration
	Elapsed  time.Duration
	Subject  string
}

func VerifyPledge(p Pledge) Decision {
	channel := strings.ToLower(strings.TrimSpace(p.Channel))
	if channel == "model" || channel == "assistant" || channel == "agent" || p.Kind == PledgeModelChannel {
		return Decision{Outcome: OutcomeDenied, Reason: "pledge must come from the local human channel"}
	}
	if p.Kind == PledgeTypo || p.Text != PledgePhrase {
		return Decision{Outcome: OutcomeDenied, Reason: "pledge text does not match"}
	}
	held := p.Duration
	if p.Elapsed > held {
		held = p.Elapsed
	}
	if p.Kind == PledgeInstantPaste || !p.Typed || held < 3*time.Second {
		return Decision{Outcome: OutcomeDenied, Reason: "pledge must be hand typed and held for at least three seconds"}
	}
	return Decision{
		Outcome: OutcomeAllowed,
		Reason:  "break-glass pledge verified",
		Receipt: pledgeReceipt(p, held),
	}
}

func BreakGlass(p Pledge) Decision {
	return VerifyPledge(p)
}

func pledgeReceipt(p Pledge, held time.Duration) string {
	subject := p.Subject
	if subject == "" {
		subject = "local-owner"
	}
	input := strings.Join([]string{
		PledgePhrase,
		subject,
		strconv.FormatInt(held.Milliseconds(), 10),
	}, "|")
	sum := sha256.Sum256([]byte(input))
	return "bg_" + hex.EncodeToString(sum[:])
}
