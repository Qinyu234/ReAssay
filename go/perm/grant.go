package perm

import (
	"fmt"

	"reassay/auth"
)

func Grant(opts Options) (Capability, error) {
	scope, err := normalizeScope(opts.Scope)
	if err != nil {
		return Capability{}, err
	}
	kinds, delegate, err := normalizeKinds(opts.Kinds, opts.Delegate)
	if err != nil {
		return Capability{}, err
	}
	rights, err := auth.Grant(opts.Options)
	if err != nil {
		return Capability{}, err
	}
	return Capability{
		scope: scope, kinds: kinds, delegate: delegate,
		rights: rights, opts: cloneAuthOptions(opts.Options),
	}, nil
}

func Attenuate(parent, child Capability) (Capability, error) {
	for _, kind := range child.kinds {
		if !knownKind(kind) {
			return Capability{}, fmt.Errorf("invalid permission: unknown permission kind %q", kind)
		}
		if !parent.hasKind(kind) {
			return Capability{}, fmt.Errorf("permission escalation: the child adds a kind the parent does not have: %q", kind)
		}
	}
	if child.delegate && !parent.delegate {
		return Capability{}, fmt.Errorf("permission escalation: the child cannot add delegate capability")
	}
	if child.hasKind(KindDelegate) && !child.delegate {
		return Capability{}, fmt.Errorf("invalid permission: the delegate kind must match the Delegate capability")
	}
	if err := scopeWithin(parent.scope, child.scope); err != nil {
		return Capability{}, err
	}
	if err := child.rights.Within(parent.rights); err != nil {
		return Capability{}, err
	}
	return cloneCapability(child), nil
}
