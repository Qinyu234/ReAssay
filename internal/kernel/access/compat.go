package access

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

type Effect uint8

const (
	Deny Effect = iota
	Allow
	Ask
)

const (
	VerbExecTool   Verb = "exec_tool"
	VerbSend       Verb = "send"
	VerbArchive    Verb = "archive"
	VerbUseSecret  Verb = "use_secret"
	VerbSecretRead Verb = "secret_read"
)

type Rule struct {
	Effect       Effect  `json:"effect"`
	ResourceType string  `json:"resource_type"`
	ResourceID   string  `json:"resource_id"`
	Verbs        []Verb  `json:"verbs"`
	PathGlobs    []string `json:"path_globs,omitempty"`
}

var (
	ErrForbidden          = errors.New("access: forbidden")
	ErrEscalationRequired = errors.New("access: escalation required")
	ErrInvalidPledge      = errors.New("access: invalid typed pledge")
)

type OutcomeKind = Outcome

const (
	OutcomeApplied          Outcome = "applied"
	OutcomePendingPledge    Outcome = "pending_pledge"
	OutcomeHaltedByConflict Outcome = "halted_by_conflict"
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
	ChallengeID  string `json:"challenge_id"`
	TargetAction string `json:"target_action"`
	TargetID     string `json:"target_id"`
	VerifiedAtMS int64  `json:"verified_at_ms"`
	Signature    string `json:"signature,omitempty"`
}

var receiptKey = make([]byte, 32)

func init() {
	_, _ = rand.Read(receiptKey)
}

var pledgeRegistry = struct {
	sync.Mutex
	challenges map[string]PledgeChallenge
}{challenges: make(map[string]PledgeChallenge)}

func IssuePledgeChallenge(action, targetID, impactSummary string) PledgeChallenge {
	now := time.Now().UnixMilli()
	bytes := make([]byte, 16)
	_, _ = rand.Read(bytes)
	challenge := PledgeChallenge{
		ChallengeID:     "pledge_" + hex.EncodeToString(bytes),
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
		VerifiedAtMS: nowMS,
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
	if !hmac.Equal([]byte(receipt.Signature), []byte(signReceipt(receipt))) {
		return ErrInvalidPledge
	}
	return nil
}

func signReceipt(receipt BreakGlassReceipt) string {
	mac := hmac.New(sha256.New, receiptKey)
	_, _ = mac.Write([]byte(receipt.ChallengeID + "\x00" + receipt.TargetAction + "\x00" + receipt.TargetID + "\x00" + fmt.Sprintf("%d", receipt.VerifiedAtMS)))
	return hex.EncodeToString(mac.Sum(nil))
}

func Evaluate(caller Caller, resourceType, resourceID string, verb Verb, relPath string) error {
	if resourceType == "workspace" && (verb == VerbWrite || verb == VerbExecTool) && criticalPath(relPath) {
		return ErrForbidden
	}
	for _, rule := range caller.Rules {
		if !ruleMatches(rule, resourceType, resourceID, verb, relPath) {
			continue
		}
		if rule.Effect == Deny {
			return ErrForbidden
		}
	}
	if caller.Admin && !criticalPath(relPath) {
		return nil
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
	switch verb {
	case VerbWrite, VerbExecTool, VerbSend, VerbArchive, VerbAdmin, VerbBreakGlass:
		return Write
	default:
		return Read
	}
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
	path := strings.ToLower(strings.TrimPrefix(relPath, "/"))
	if path == ".git" || path == ".git/config" || strings.HasPrefix(path, ".git/hooks/") {
		return true
	}
	first := path
	if index := strings.IndexByte(first, '/'); index >= 0 {
		first = first[:index]
	}
	return path == ".reassay" || strings.HasPrefix(path, ".reassay/") || strings.HasPrefix(first, ".env")
}

func MatchPathGlobLinear(pattern, relPath string) bool {
	if pattern == "" || len(pattern) > 256 || len(relPath) > 4096 || strings.Contains(pattern, "\\") {
		return false
	}
	patternParts := strings.Split(strings.Trim(pattern, "/"), "/")
	pathParts := strings.Split(strings.Trim(relPath, "/"), "/")
	if len(patternParts) > 16 || len(pathParts) == 0 {
		return false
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
		if patternIndex < len(collapsed) && matchGlobSegment(collapsed[patternIndex], pathParts[pathIndex]) {
			patternIndex++
			pathIndex++
		} else if patternIndex < len(collapsed) && collapsed[patternIndex] == "**" {
			starIndex = patternIndex
			starPathIndex = pathIndex
			patternIndex++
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

func matchGlobSegment(pattern, value string) bool {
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
