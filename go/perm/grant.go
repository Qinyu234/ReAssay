package perm

import "fmt"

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
