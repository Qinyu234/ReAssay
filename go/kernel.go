package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

func SnapshotID(parent string, files map[string]string) string {
	keys := make([]string, 0, len(files))
	for key := range files {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	digest := sha256.New()
	digest.Write([]byte("reassay/snapshot/v1\n"))
	digest.Write([]byte(parent))
	digest.Write([]byte{'\n'})
	for _, key := range keys {
		digest.Write([]byte(key))
		digest.Write([]byte{'='})
		digest.Write([]byte(files[key]))
		digest.Write([]byte{'\n'})
	}
	return hex.EncodeToString(digest.Sum(nil))
}

func DeltaID(parent string, forward, backward []Change, instruction string) string {
	digest := sha256.New()
	digest.Write([]byte("reassay/frame/v3\n"))
	digest.Write([]byte(parent))
	digest.Write([]byte{'\n'})
	digest.Write([]byte(instruction))
	digest.Write([]byte{'\n'})
	write := func(tag byte, c Change) {
		digest.Write([]byte{tag})
		digest.Write([]byte(c.Path))
		digest.Write([]byte{0})
		digest.Write([]byte(c.Before))
		digest.Write([]byte{0})
		digest.Write([]byte(c.After))
		digest.Write([]byte{'\n'})
	}
	for _, c := range forward {
		write('F', c)
	}
	for _, c := range backward {
		write('B', c)
	}
	return hex.EncodeToString(digest.Sum(nil))
}

func ShortID(id string) string {
	if len(id) <= 12 {
		return id
	}
	return id[:12]
}

type Tool interface {
	Name() string
	Capability() string
	Run(in []byte) ([]byte, error)
}

type Observation struct {
	Key string `json:"key"`
	In  string `json:"in"`
	Out string `json:"out,omitempty"`
}

const (
	OriginPin     = "pin"
	OriginAcquire = "acquire"
)

type InputSet struct {
	Origin string        `json:"origin"`
	Obs    []Observation `json:"obs"`
}

func (s InputSet) Keys() []string {
	keys := make([]string, 0, len(s.Obs))
	for _, observation := range s.Obs {
		keys = append(keys, observation.Key)
	}
	return keys
}

type Mode string

const (
	ModeReplay  Mode = "replay"
	ModeExplore Mode = "explore"
)

func ParseMode(value string) (Mode, error) {
	switch Mode(value) {
	case ModeReplay:
		return ModeReplay, nil
	case ModeExplore:
		return ModeExplore, nil
	default:
		return "", fmt.Errorf("%w: %q is neither replay nor explore", ErrUnsupported, value)
	}
}

func (m Mode) Origin() string {
	if m == ModeReplay {
		return OriginPin
	}
	return OriginAcquire
}

type Denial string

const (
	DenialNoGrant   Denial = "no_grant"
	DenialNotYet    Denial = "not_yet"
	DenialExpired   Denial = "expired"
	DenialNotCausal Denial = "not_causal"
	DenialApprover  Denial = "no_approver"
	DenialExhausted Denial = "exhausted"
	// DenialScope: the grant is real and current, but it does not cover the keys
	// this call would touch.
	DenialScope Denial = "scope"
)

type Grant struct {
	V          int      `json:"v"`
	Kind       string   `json:"kind"`
	Seq        uint64   `json:"seq,omitempty"`
	Prev       string   `json:"prev,omitempty"`
	GrantID    string   `json:"grant_id"`
	User       string   `json:"user_id"`
	Capability string   `json:"capability"`
	Version    string   `json:"version"`
	Paths      []string `json:"paths,omitempty"`
	MaxUses    int      `json:"max_uses,omitempty"`
	IssuedBy   string   `json:"issued_by"`
	IssuedAt   int64    `json:"issued_at"`
	ExpiresAt  int64    `json:"expires_at"`
	RevokedAt  int64    `json:"revoked_at,omitempty"`
}

type Denied struct {
	Denial Denial
	Detail string
}

func (d Denied) Error() string {
	return fmt.Sprintf("%s: %s", d.Denial, d.Detail)
}

// Kind is the denial class, so a record can say why it was refused without a
// reader having to parse the sentence.
func (d Denied) Kind() string { return string(d.Denial) }

func deny(code Denial, format string, args ...any) error {
	return Denied{Denial: code, Detail: fmt.Sprintf(format, args...)}
}

func (g Grant) Authorize(tool Tool, checkpointAt, at int64) error {
	return g.AuthorizeFor("", tool, nil, checkpointAt, at, 0)
}

// Covers reports whether every path is inside the grant's scope.
//
// An absent scope means none was declared, and then the gate is the grant itself.
// A declared scope narrows it: `**` is the spelling for the whole world, and a
// plain entry covers itself and everything under it. There is deliberately no glob
// engine — a pattern language would need its own semantics, its own tests, and a
// second way to say the same thing.
func (g Grant) Covers(paths []string) bool {
	if len(g.Paths) == 0 {
		return true
	}
	for _, scope := range g.Paths {
		if scope == "**" {
			return true
		}
	}
	for _, path := range paths {
		inside := false
		for _, scope := range g.Paths {
			if path == scope || strings.HasPrefix(path, strings.TrimSuffix(scope, "/")+"/") {
				inside = true
				break
			}
		}
		if !inside {
			return false
		}
	}
	return true
}

// AuthorizeFor adds the two things a call needs beyond the tool itself: who is
// calling, how many uses the grant has already been charged, and which keys the
// call would touch. Uses are derived from history, never stored, so a grant cannot
// drift from the calls that spent it.
func (g Grant) AuthorizeFor(user string, tool Tool, paths []string, checkpointAt, at int64, used int) error {
	if g.RevokedAt != 0 && at >= g.RevokedAt {
		return deny(DenialExpired, "grant %s revoked at %d", g.GrantID, g.RevokedAt)
	}
	if g.User != "" && user != "" && g.User != user {
		return deny(DenialNoGrant, "grant %s is for %q, call is from %q", g.GrantID, g.User, user)
	}
	if g.Capability != tool.Capability() {
		return deny(DenialNoGrant, "grant covers capability %q, tool is %q", g.Capability, tool.Capability())
	}
	if g.Version != tool.Name() {
		return deny(DenialNoGrant, "grant covers %s, tool is %s", g.Version, tool.Name())
	}
	if !g.Covers(paths) {
		return deny(DenialScope, "grant %s covers %s, call would touch %s",
			g.GrantID, strings.Join(g.Paths, ", "), strings.Join(paths, ", "))
	}
	if g.IssuedBy == "" {
		return deny(DenialApprover, "a new implementation needs an approver")
	}
	if at < g.IssuedAt {
		return deny(DenialNotYet, "grant is effective from %d, asked at %d", g.IssuedAt, at)
	}
	if g.ExpiresAt != 0 && at >= g.ExpiresAt {
		return deny(DenialExpired, "grant expired at %d, asked at %d", g.ExpiresAt, at)
	}
	if g.IssuedAt > checkpointAt {
		return deny(DenialNotCausal, "grant issued at %d, but the checkpoint it would explain is %d", g.IssuedAt, checkpointAt)
	}
	if g.MaxUses > 0 && used >= g.MaxUses {
		return deny(DenialExhausted, "grant %s allows %d use(s), %d already spent", g.GrantID, g.MaxUses, used)
	}
	return nil
}

type Authorizer struct {
	grants []Grant
}

func NewAuthorizer(grants []Grant) *Authorizer { return &Authorizer{grants: grants} }

func (a *Authorizer) Permit(tool Tool, checkpointAt, at int64) (Grant, error) {
	var last error
	for _, grant := range a.grants {
		if err := grant.Authorize(tool, checkpointAt, at); err != nil {
			last = err
			continue
		}
		return grant, nil
	}
	if last == nil {
		return Grant{}, deny(DenialNoGrant, "no grant for %s", tool.Name())
	}
	return Grant{}, last
}

type Event struct {
	Origin  int    `json:"origin"`
	Delta   int    `json:"delta"`
	Kind    string `json:"kind"`
	Payload string `json:"payload"`
}

type Emitter struct{ events []Event }

func (e *Emitter) Raise(delta int, kind, payload string) {
	e.events = append(e.events, Event{Origin: 0, Delta: delta, Kind: kind, Payload: payload})
}

func (e *Emitter) Events() []Event {
	return append([]Event(nil), e.events...)
}

func (e *Emitter) Counts() map[string]int {
	counts := make(map[string]int, len(e.events))
	for _, event := range e.events {
		counts[event.Kind]++
	}
	return counts
}

func preview(store *Store, id string) string {
	if id == "" {
		return ""
	}
	b, err := store.Get(id)
	if err != nil {
		return "<" + err.Error() + ">"
	}
	const limit = 240
	if len(b) > limit {
		return string(b[:limit]) + "…"
	}
	return string(b)
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func normalizePath(path string) string {
	path = strings.ReplaceAll(path, "\\", "/")
	path = strings.TrimPrefix(path, "./")
	return path
}
