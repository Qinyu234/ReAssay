package access

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"strings"
	"sync"
	"time"

	"reassay/internal/alt/kernel/clock"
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

type Effect uint8

const (
	Deny Effect = iota
	Allow
	Ask
)

type Verb string

const (
	VerbRead       Verb = "read"
	VerbWrite      Verb = "write"
	VerbExecTool   Verb = "exec_tool"
	VerbSend       Verb = "send"
	VerbArchive    Verb = "archive"
	VerbUseSecret  Verb = "use_secret"
	VerbAdmin      Verb = "admin"
	VerbSecretRead Verb = "secret_read"
)

type Rule struct {
	Effect       Effect   `json:"effect"`
	ResourceType string   `json:"resource_type"`
	ResourceID   string   `json:"resource_id"`
	Verbs        []Verb   `json:"verbs"`
	PathGlobs    []string `json:"path_globs,omitempty"`
}

type Caller struct {
	Subject    string                `json:"subject"`
	Admin      bool                  `json:"admin"`
	Rules      []Rule                `json:"rules,omitempty"`
	Workspaces map[string]Permission `json:"workspaces,omitempty"`
	Sessions   map[string]Permission `json:"sessions,omitempty"`
	Channel    string                `json:"channel,omitempty"`
}

func Owner(subject string) Caller {
	if subject == "" {
		subject = "local-owner"
	}
	return Caller{Subject: subject, Admin: true, Channel: "human"}
}

func (c Caller) CanWorkspace(workspaceID string, required Permission) bool {
	if required != Read && required != Write {
		return false
	}
	if c.Admin {
		return true
	}
	grant := c.Workspaces[workspaceID]
	return grant == Write || grant == required
}

func (c Caller) CanSession(sessionID string, required Permission) bool {
	if required != Read && required != Write {
		return false
	}
	if c.Admin {
		return true
	}
	grant := c.Sessions[sessionID]
	return grant == Write || grant == required
}

var (
	ErrForbidden          = errors.New("access: forbidden")
	ErrEscalationRequired = errors.New("access: escalation required")
	ErrInvalidPledge      = errors.New("access: invalid typed pledge")
)

func Evaluate(caller Caller, resourceType, resourceID string, verb Verb, relPath string) error {
	if resourceType == "workspace" && (verb == VerbWrite || verb == VerbExecTool) && criticalPath(relPath) {
		return ErrForbidden
	}
	allowed := false
	ask := false
	for _, rule := range caller.Rules {
		if !ruleMatches(rule, resourceType, resourceID, verb, relPath) {
			continue
		}
		if rule.Effect == Deny {
			return ErrForbidden
		}
		if rule.Effect == Allow {
			allowed = true
		}
		if rule.Effect == Ask {
			ask = true
		}
	}
	if caller.Admin || allowed {
		return nil
	}
	if ask {
		return ErrEscalationRequired
	}
	if resourceType == "workspace" && caller.CanWorkspace(resourceID, permissionForVerb(verb)) {
		return nil
	}
	if resourceType == "session" && caller.CanSession(resourceID, permissionForVerb(verb)) {
		return nil
	}
	return ErrForbidden
}

func permissionForVerb(verb Verb) Permission {
	if verb == VerbWrite || verb == VerbExecTool || verb == VerbSend || verb == VerbArchive {
		return Write
	}
	return Read
}

func ruleMatches(rule Rule, resourceType, resourceID string, verb Verb, relPath string) bool {
	if rule.ResourceType != resourceType && rule.ResourceType != "*" {
		return false
	}
	if rule.ResourceID != "*" && rule.ResourceID != resourceID {
		return false
	}
	verbMatched := false
	for _, candidate := range rule.Verbs {
		if candidate == verb || candidate == "*" {
			verbMatched = true
			break
		}
	}
	if !verbMatched {
		return false
	}
	if len(rule.PathGlobs) == 0 {
		return true
	}
	for _, pattern := range rule.PathGlobs {
		if MatchPathGlobLinear(pattern, relPath) {
			return true
		}
	}
	return false
}

func criticalPath(relPath string) bool {
	cleaned := strings.ToLower(path.Clean(strings.ReplaceAll(strings.TrimPrefix(relPath, "/"), "\\", "/")))
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return true
	}
	if cleaned == ".git" || strings.HasPrefix(cleaned, ".git/") {
		return cleaned == ".git/config" || cleaned == ".git/hooks" || strings.HasPrefix(cleaned, ".git/hooks/")
	}
	return cleaned == ".reassay" || strings.HasPrefix(cleaned, ".reassay/") || strings.HasPrefix(cleaned, ".env")
}

func MatchPathGlobLinear(pattern, relPath string) bool {
	if len(pattern) == 0 || len(pattern) > 256 || len(relPath) > 4096 || strings.Contains(pattern, "\\") {
		return false
	}
	patternParts := strings.Split(strings.Trim(pattern, "/"), "/")
	pathParts := strings.Split(strings.Trim(relPath, "/"), "/")
	if len(patternParts) > 16 || relPath == "" {
		return false
	}
	for _, part := range pathParts {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	collapsed := patternParts[:0]
	for _, part := range patternParts {
		if part == "" || part == "." || part == ".." {
			return false
		}
		if part == "**" && len(collapsed) > 0 && collapsed[len(collapsed)-1] == "**" {
			continue
		}
		collapsed = append(collapsed, part)
	}
	patternIndex := 0
	pathIndex := 0
	starIndex := -1
	starPathIndex := 0
	for pathIndex < len(pathParts) {
		if patternIndex < len(collapsed) && collapsed[patternIndex] == "**" {
			starIndex = patternIndex
			starPathIndex = pathIndex
			patternIndex++
		} else if patternIndex < len(collapsed) && matchSegment(collapsed[patternIndex], pathParts[pathIndex]) {
			patternIndex++
			pathIndex++
		} else if starIndex >= 0 {
			patternIndex = starIndex + 1
			starPathIndex++
			pathIndex = starPathIndex
		} else {
			return false
		}
	}
	for patternIndex < len(collapsed) && collapsed[patternIndex] == "**" {
		patternIndex++
	}
	return patternIndex == len(collapsed)
}

func matchSegment(pattern, value string) bool {
	if value == "" {
		return pattern == ""
	}
	if pattern == "*" {
		return true
	}
	patternIndex := 0
	valueIndex := 0
	starIndex := -1
	starValueIndex := 0
	for valueIndex < len(value) {
		if patternIndex < len(pattern) && pattern[patternIndex] == value[valueIndex] {
			patternIndex++
			valueIndex++
		} else if patternIndex < len(pattern) && pattern[patternIndex] == '*' {
			starIndex = patternIndex
			starValueIndex = valueIndex
			patternIndex++
		} else if starIndex >= 0 {
			patternIndex = starIndex + 1
			starValueIndex++
			valueIndex = starValueIndex
		} else {
			return false
		}
	}
	for patternIndex < len(pattern) && pattern[patternIndex] == '*' {
		patternIndex++
	}
	return patternIndex == len(pattern)
}

type OutcomeKind string

const (
	OutcomeApplied          OutcomeKind = "applied"
	OutcomeDenied           OutcomeKind = "denied"
	OutcomePendingPledge    OutcomeKind = "pending_pledge"
	OutcomeHaltedByConflict OutcomeKind = "halted_by_conflict"
)

type PledgeChallenge struct {
	ChallengeID     string `json:"challenge_id"`
	TargetAction    string `json:"target_action"`
	TargetID        string `json:"target_id"`
	PledgePrompt    string `json:"pledge_prompt"`
	IssuedAtMS      int64  `json:"issued_at_ms"`
	MinTypingTimeMS int64  `json:"min_typing_time_ms"`
	ExpiresAtMS     int64  `json:"expires_at_ms"`
}

type BreakGlassReceipt struct {
	ChallengeID  string          `json:"challenge_id"`
	TargetAction string          `json:"target_action"`
	TargetID     string          `json:"target_id"`
	VerifiedAt   clock.Timestamp `json:"verified_at"`
	Signature    string          `json:"signature,omitempty"`
}

type Decision struct {
	Outcome    OutcomeKind      `json:"outcome"`
	ReasonCode string           `json:"reason_code,omitempty"`
	Challenge  *PledgeChallenge `json:"challenge,omitempty"`
}

var receiptKey = make([]byte, 32)

func init() {
	if _, err := rand.Read(receiptKey); err != nil {
		panic(err)
	}
}

var pledgeRegistry = struct {
	sync.Mutex
	challenges map[string]PledgeChallenge
	receipts   map[string]struct{}
}{challenges: make(map[string]PledgeChallenge), receipts: make(map[string]struct{})}

func IssuePledgeChallenge(action, targetID, impactSummary string) PledgeChallenge {
	now := time.Now().UnixMilli()
	challengeIDBytes := make([]byte, 16)
	if _, err := rand.Read(challengeIDBytes); err != nil {
		panic(err)
	}
	challenge := PledgeChallenge{
		ChallengeID:     "pledge_" + hex.EncodeToString(challengeIDBytes),
		TargetAction:    action,
		TargetID:        targetID,
		PledgePrompt:    fmt.Sprintf("I authorize %s for %s. %s", action, targetID, impactSummary),
		IssuedAtMS:      now,
		MinTypingTimeMS: 3000,
		ExpiresAtMS:     now + 60000,
	}
	pledgeRegistry.Lock()
	pledgeRegistry.challenges[challenge.ChallengeID] = challenge
	pledgeRegistry.Unlock()
	return challenge
}

func VerifyTypedPledge(ch PledgeChallenge, typedText string, typingElapsedMS, nowMS int64, isHumanChannel bool) (BreakGlassReceipt, error) {
	return VerifyTypedPledgeEvent(ch, typedText, typingElapsedMS, nowMS, isHumanChannel, false)
}

func VerifyTypedPledgeEvent(ch PledgeChallenge, typedText string, typingElapsedMS, nowMS int64, isHumanChannel, pasted bool) (BreakGlassReceipt, error) {
	if !isHumanChannel || pasted || typedText != ch.PledgePrompt || typingElapsedMS < ch.MinTypingTimeMS {
		return BreakGlassReceipt{}, ErrInvalidPledge
	}
	if nowMS < ch.IssuedAtMS || nowMS > ch.ExpiresAtMS {
		return BreakGlassReceipt{}, ErrInvalidPledge
	}
	receipt := BreakGlassReceipt{
		ChallengeID:  ch.ChallengeID,
		TargetAction: ch.TargetAction,
		TargetID:     ch.TargetID,
		VerifiedAt:   clock.Timestamp{WallMS: nowMS, Node: "local-owner"},
	}
	receipt.Signature = signReceipt(receipt)
	pledgeRegistry.Lock()
	registered, exists := pledgeRegistry.challenges[ch.ChallengeID]
	if !exists || registered != ch {
		pledgeRegistry.Unlock()
		return BreakGlassReceipt{}, ErrInvalidPledge
	}
	delete(pledgeRegistry.challenges, ch.ChallengeID)
	pledgeRegistry.Unlock()
	return receipt, nil
}

func VerifyReceipt(receipt BreakGlassReceipt) error {
	if receipt.TargetAction == "" || receipt.TargetID == "" || receipt.ChallengeID == "" {
		return ErrInvalidPledge
	}
	if receipt.VerifiedAt.Validate() != nil || !hmac.Equal([]byte(receipt.Signature), []byte(signReceipt(receipt))) {
		return ErrInvalidPledge
	}
	pledgeRegistry.Lock()
	defer pledgeRegistry.Unlock()
	if _, used := pledgeRegistry.receipts[receipt.Signature]; used {
		return ErrInvalidPledge
	}
	pledgeRegistry.receipts[receipt.Signature] = struct{}{}
	return nil
}

func signReceipt(receipt BreakGlassReceipt) string {
	mac := hmac.New(sha256.New, receiptKey)
	_, _ = mac.Write([]byte(receipt.ChallengeID + "\x00" + receipt.TargetAction + "\x00" + receipt.TargetID + "\x00" + receipt.VerifiedAt.String()))
	return hex.EncodeToString(mac.Sum(nil))
}
