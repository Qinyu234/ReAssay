package perm

import (
	"fmt"

	"reassay/auth"
)

func (c Capability) Scope() Scope { return c.scope }

func (c Capability) Kinds() []Kind { return cloneKinds(c.kinds) }

func (c Capability) Delegate() bool { return c.delegate }

func (c Capability) Narrow(childSession string, delegate bool) (Capability, error) {
	target, err := normalizeID("session", childSession)
	if err != nil {
		return Capability{}, err
	}
	if target == "" {
		return Capability{}, fmt.Errorf("permission escalation: a child session id is required; the parent session scope is %q", c.scope.SessionID)
	}
	if delegate && !c.delegate {
		return Capability{}, fmt.Errorf("permission escalation: the parent capability is not delegable, so the child cannot add delegate")
	}
	narrowed := cloneCapability(c)
	narrowed.scope.SessionID = target
	if !delegate {
		narrowed.delegate = false
		narrowed.kinds = removeKind(narrowed.kinds, KindDelegate)
	}
	return narrowed, nil
}

func (c Capability) Rights() auth.Rights { return c.rights }

func (c Capability) Allows(kind Kind, scope Scope) error {
	if !knownKind(kind) {
		return fmt.Errorf("denied: unknown permission kind %q", kind)
	}
	requested, err := normalizeScope(scope)
	if err != nil {
		return err
	}
	if !c.hasKind(kind) {
		return fmt.Errorf("denied %s: the capability does not have this permission", kind)
	}
	if kind == KindDelegate && !c.delegate {
		return fmt.Errorf("denied delegate: the capability is not delegable")
	}
	return scopeWithin(c.scope, requested)
}
