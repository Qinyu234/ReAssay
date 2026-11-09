package main

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
)

type Tier int

const (
	TierT0 Tier = iota
	TierT1
	TierT3
)

func (t Tier) String() string {
	switch t {
	case TierT0:
		return "T0"
	case TierT1:
		return "T1"
	case TierT3:
		return "T3"
	}
	return "?"
}

type IOSchema struct {
	Type       string
	Properties map[string]string
	Required   []string
}

type Pred struct {
	Field string
	Op    string
	Value any
}

type Loop struct {
	Kind string
	Over string
	Max  int
	Sub  []Node
}

type Node struct {
	Ref  string
	Out  string
	In   []string
	IsIO bool
	Auth string
}

type Body struct {
	Kind string

	IO          *IOSchema
	Impl        string
	Determinism string
	SideEffects []string

	Graph []Node
	Preds map[string]Pred
	Loops []Loop
	Refs  []string

	Channel       string
	Effect        string
	Target        string
	PayloadSchema *IOSchema
	AuthRef       string
	AuthConfirm   string

	Params      map[string]any
	Abstraction string
}

type Manifest struct {
	ID              string
	ContractVersion string
	Store           string
	Signature       string
	Deps            []string
	InheritsFrom    string
	Caps            []string
	Supersedes      string
	Tombstone       bool
	Body            Body
}

func (m Manifest) Tier() Tier {
	switch m.Body.Kind {
	case "atomic":
		return TierT0
	case "composite":
		return TierT1
	case "event_template":
		return TierT3
	}
	return TierT0
}

type registryState struct {
	pre  map[string]Manifest
	user map[string]Manifest
}

type Registry struct {
	mu sync.Mutex
	// persistMu serializes a Commit (or Tombstone) together with the SaveUser
	// that follows it, so the file on disk always reflects the state just
	// committed. Without it, SaveUser snapshots the state pointer inside its
	// lock but writes outside it, and a concurrent Commit can replace that
	// pointer, causing a persisted file to silently drop a just-registered
	// entry. It is independent of mu.
	persistMu sync.Mutex
	st        atomic.Pointer[registryState]
}

func NewRegistry() *Registry {
	r := &Registry{}
	r.st.Store(&registryState{pre: map[string]Manifest{}, user: map[string]Manifest{}})
	return r
}

func (r *Registry) state() *registryState { return r.st.Load() }

func cloneState(s *registryState) *registryState {
	next := &registryState{
		pre:  make(map[string]Manifest, len(s.pre)),
		user: make(map[string]Manifest, len(s.user)),
	}
	for k, v := range s.pre {
		next.pre[k] = v
	}
	for k, v := range s.user {
		next.user[k] = v
	}
	return next
}

func (r *Registry) update(fn func(*registryState) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	next := cloneState(r.state())
	if err := fn(next); err != nil {
		return err
	}
	r.st.Store(next)
	return nil
}

func (r *Registry) RegisterPre(m Manifest) {
	_ = r.update(func(s *registryState) error {
		s.pre[m.ID] = m
		return nil
	})
}

func (r *Registry) RegisterUser(m Manifest) error { return r.Commit(m, "") }

func (r *Registry) Commit(m Manifest, supersedes string) error {
	return r.update(func(s *registryState) error {
		if _, inPre := s.pre[m.ID]; inPre {
			return fmt.Errorf("registry: user manifest %q collides with pre-registry (no silent replace)", m.ID)
		}
		if _, exists := s.user[m.ID]; exists {
			return fmt.Errorf("registry: user manifest %q already exists (append-only, no overwrite)", m.ID)
		}
		if supersedes != "" {
			if _, ok := s.user[supersedes]; !ok {
				return fmt.Errorf("registry: cannot edit %q — not in the user table", supersedes)
			}
		}
		s.user[m.ID] = m
		if supersedes != "" {
			old := s.user[supersedes]
			old.Tombstone = true
			s.user[supersedes] = old
		}
		return nil
	})
}

func (r *Registry) TombstoneUser(id string) error {
	return r.update(func(s *registryState) error {
		m, ok := s.user[id]
		if !ok {
			return fmt.Errorf("registry: user manifest %q not found", id)
		}
		m.Tombstone = true
		s.user[id] = m
		return nil
	})
}

// ReplaceUser installs the user table wholesale. Journal replay of register
// records is the authority; registry.json is only a cache.
func (r *Registry) ReplaceUser(user map[string]Manifest) {
	_ = r.update(func(s *registryState) error {
		next := make(map[string]Manifest, len(user))
		for id, m := range user {
			next[id] = m
		}
		s.user = next
		return nil
	})
}

// ApplyRegisters rebuilds the user table from append-only register history.
func (r *Registry) ApplyRegisters(regs []RegisterRecord) {
	user := map[string]Manifest{}
	for _, rec := range regs {
		switch rec.Action {
		case "register", "supersede":
			if rec.Supersedes != "" {
				if old, ok := user[rec.Supersedes]; ok {
					old.Tombstone = true
					user[rec.Supersedes] = old
				}
			}
			user[rec.Manifest.ID] = rec.Manifest
		case "tombstone":
			m := rec.Manifest
			if existing, ok := user[m.ID]; ok {
				m = existing
			}
			m.Tombstone = true
			user[m.ID] = m
		}
	}
	r.ReplaceUser(user)
}

func lookupIn(s *registryState, id string) (Manifest, error) {
	inPre, okPre := s.pre[id]
	inUser, okUser := s.user[id]
	if okPre && okUser {
		return Manifest{}, fmt.Errorf("registry: %q present in both pre and user (conflict, no silent replace)", id)
	}
	if okPre {
		return inPre, nil
	}
	if okUser {
		return inUser, nil
	}
	return Manifest{}, fmt.Errorf("registry: %q not found", id)
}

func (r *Registry) Lookup(id string) (Manifest, error) { return lookupIn(r.state(), id) }

func allIn(s *registryState) ([]Manifest, error) {
	var out []Manifest
	for _, m := range s.pre {
		if _, clash := s.user[m.ID]; clash {
			return nil, fmt.Errorf("registry: %q collision on merge", m.ID)
		}
		out = append(out, m)
	}
	for _, m := range s.user {
		out = append(out, m)
	}
	return out, nil
}

func (r *Registry) All() ([]Manifest, error) { return allIn(r.state()) }

func (r *Registry) GetUser(id string) (Manifest, bool) {
	m, ok := r.state().user[id]
	return m, ok
}

func (r *Registry) Filter(q, tier, store string) []Manifest {
	all, err := r.All()
	if err != nil {
		return nil
	}
	q = strings.ToLower(strings.TrimSpace(q))
	var out []Manifest
	for _, m := range all {
		if q != "" && !strings.Contains(strings.ToLower(m.ID+" "+m.Body.Abstraction), q) {
			continue
		}
		if tier != "" && m.Tier().String() != tier {
			continue
		}
		if store != "" && m.Store != store {
			continue
		}
		out = append(out, m)
	}
	return out
}

const maxInheritanceDepth = 32

func effectiveCapsIn(s *registryState, m Manifest) []string {
	seen := map[string]bool{}
	cur := m
	for depth := 0; depth < maxInheritanceDepth; depth++ {
		if len(cur.Caps) > 0 {
			return cur.Caps
		}
		if cur.InheritsFrom == "" || seen[cur.InheritsFrom] {
			break
		}
		seen[cur.InheritsFrom] = true
		parent, err := lookupIn(s, cur.InheritsFrom)
		if err != nil {
			break
		}
		cur = parent
	}
	if cur.Body.Kind == "composite" {
		var refs []string
		for _, n := range cur.Body.Graph {
			refs = append(refs, n.Ref)
		}
		return refs
	}
	return nil
}

func inheritanceChainError(s *registryState, m Manifest) error {
	seen := map[string]bool{}
	cur := m
	for depth := 0; cur.InheritsFrom != ""; depth++ {
		if depth >= maxInheritanceDepth {
			return fmt.Errorf("registry: inheritance chain exceeds %d hops", maxInheritanceDepth)
		}
		if seen[cur.InheritsFrom] {
			return fmt.Errorf("registry: inheritance cycle at %q — child ≤ parent cannot be established", cur.InheritsFrom)
		}
		seen[cur.InheritsFrom] = true
		parent, err := lookupIn(s, cur.InheritsFrom)
		if err != nil {
			return fmt.Errorf("registry: inherits_from %q not found", cur.InheritsFrom)
		}
		cur = parent
	}
	return nil
}

func toSet(s []string) map[string]bool {
	set := make(map[string]bool, len(s))
	for _, x := range s {
		set[x] = true
	}
	return set
}

func (r *Registry) ValidateInheritance(m Manifest) error {
	if m.InheritsFrom == "" {
		return nil
	}
	s := r.state()
	if err := inheritanceChainError(s, m); err != nil {
		return err
	}
	parent, err := lookupIn(s, m.InheritsFrom)
	if err != nil {
		return fmt.Errorf("registry: inherits_from %q not found", m.InheritsFrom)
	}
	parentCaps := toSet(effectiveCapsIn(s, parent))
	for _, c := range m.Caps {
		if !parentCaps[c] {
			return fmt.Errorf("registry: capability %q exceeds parent scope — child ≤ parent (spec §4.4.2)", c)
		}
	}
	childCaps := toSet(effectiveCapsIn(s, m))
	if m.Body.Kind == "composite" {
		for _, n := range m.Body.Graph {
			if !childCaps[n.Ref] {
				return fmt.Errorf("registry: node %q refs %q outside inherited scope — child ≤ parent (spec §4.4.2)", n.Out, n.Ref)
			}
		}
	}
	if m.Body.Kind == "event_template" && m.Body.Target != "" {
		if !childCaps[m.Body.Target] {
			return fmt.Errorf("registry: T3 target %q outside inherited scope — child ≤ parent (spec §4.4.2)", m.Body.Target)
		}
	}
	return nil
}

type authGate interface {
	PermitIO(capID, authRef string) bool
}

type DenyEvent struct {
	Capability string
	AuthRef    string
	Reason     string
}

func runCompositeIn(s *registryState, id string, gate authGate) (emitted []EmitEvent, denies []DenyEvent, err error) {
	m, err := lookupIn(s, id)
	if err != nil {
		return nil, nil, err
	}
	if m.Tier() != TierT1 {
		return nil, nil, fmt.Errorf("registry: %q is not a T1 composite", id)
	}
	for _, n := range m.Body.Graph {
		capM, err := lookupIn(s, n.Ref)
		if err != nil {
			return nil, nil, fmt.Errorf("registry: type restriction failed: node %q refs unknown %q", n.Out, n.Ref)
		}
		if n.IsIO {
			if !gate.PermitIO(n.Ref, n.Auth) {
				denies = append(denies, DenyEvent{Capability: n.Ref, AuthRef: n.Auth, Reason: "aop auth gate denied"})
				return emitted, denies, nil
			}
		}
		if capM.Tier() == TierT3 {
			emitted = append(emitted, EmitEvent{
				Template: capM.ID, Channel: capM.Body.Channel,
				Target: capM.Body.Target, AuthRef: capM.Body.AuthRef,
				Scope: "task",
			})
		}
	}
	return emitted, denies, nil
}

func (r *Registry) RunComposite(id string, gate authGate) ([]EmitEvent, []DenyEvent, error) {
	return runCompositeIn(r.state(), id, gate)
}

type EmitEvent struct {
	Template string
	Channel  string
	Target   string
	AuthRef  string
	Scope    string
}

func Replay(events []EmitEvent, scope string) (replayed, recordedOnly []EmitEvent) {
	for _, e := range events {
		if scope == "task" {
			recordedOnly = append(recordedOnly, e)
		} else {
			replayed = append(replayed, e)
		}
	}
	return replayed, recordedOnly
}

type Settings struct {
	ExternalVeto []string `json:"external_veto"`
	CorePaths    []string `json:"core_paths"`
}

type EmissionDecision struct {
	Template string
	Channel  string
	Target   string
	AuthRef  string
	Level    string
	Permit   bool
	Reason   string
}

func (r *Registry) Emit(id string, gate authGate, settings Settings, breaking bool) (permitted []EmitEvent, decisions []EmissionDecision, denies []DenyEvent, err error) {
	s := r.state()
	emitted, denies, err := runCompositeIn(s, id, gate)
	if err != nil {
		return nil, nil, denies, err
	}
	for _, e := range emitted {
		m, lerr := lookupIn(s, e.Template)
		if lerr != nil {
			decisions = append(decisions, EmissionDecision{Template: e.Template, Level: "L4", Permit: false, Reason: "template not registered"})
			continue
		}
		d := decideEmission(m, settings, breaking)
		decisions = append(decisions, d)
		if d.Permit {
			permitted = append(permitted, e)
		}
	}
	return permitted, decisions, denies, nil
}

func (r *Registry) EmitTemplate(id string, settings Settings, breaking bool) (EmitEvent, EmissionDecision, error) {
	m, err := lookupIn(r.state(), id)
	if err != nil {
		return EmitEvent{}, EmissionDecision{}, err
	}
	if m.Tier() != TierT3 {
		return EmitEvent{}, EmissionDecision{}, fmt.Errorf("registry: %q is not a T3 event template", id)
	}
	d := decideEmission(m, settings, breaking)
	e := EmitEvent{Template: m.ID, Channel: m.Body.Channel, Target: m.Body.Target, AuthRef: m.Body.AuthRef, Scope: "task"}
	return e, d, nil
}

func isExternalChannel(channel string) bool {
	return strings.EqualFold(strings.TrimSpace(channel), "external")
}

func decideEmission(m Manifest, settings Settings, breaking bool) EmissionDecision {
	d := EmissionDecision{Template: m.ID, Channel: m.Body.Channel, Target: m.Body.Target, AuthRef: m.Body.AuthRef}
	if m.Body.Kind != "event_template" {
		d.Level = "L2"
		d.Permit = true
		d.Reason = "non-effect node is not gated by the permission levels"
		return d
	}
	if isExternalChannel(m.Body.Channel) && strings.TrimSpace(m.Body.AuthRef) == "" {
		if breaking {
			d.Level = "breaking"
			d.Permit = true
			d.Reason = "L0 ceiling loosened by developer mode (breaking)"
			return d
		}
		d.Level = "L0"
		d.Permit = false
		d.Reason = "external effect without an explicit credential is barred by trace integrity (L0 ceiling); enable breaking to override"
		return d
	}
	for _, v := range settings.ExternalVeto {
		if v == m.ID {
			d.Level = "L1"
			d.Permit = false
			d.Reason = "vetoed by settings-level higher permission (L1 overrides L2 always-allow)"
			return d
		}
	}
	switch m.Body.AuthConfirm {
	case "preauthorized":
		d.Level = "L2"
		d.Permit = true
		d.Reason = "pre-authorized (Always allow)"
	case "per_emission":
		d.Level = "L3"
		d.Permit = true
		d.Reason = "allow once (confirm each emission)"
	default:
		d.Level = "L4"
		d.Permit = false
		d.Reason = "no authorization recorded (Deny)"
	}
	return d
}
