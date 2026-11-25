package perm

import "fmt"

func (c Capability) AllowsRead(path string) error {
	if !c.hasKind(KindRead) {
		return fmt.Errorf("denied read %q: the capability has no read permission", path)
	}
	if err := c.withinPathScope(path); err != nil {
		return err
	}
	return c.rights.AllowsRead(path)
}

func (c Capability) AllowsWrite(path string) error {
	if !c.hasKind(KindWrite) {
		return fmt.Errorf("denied write %q: the capability has no write permission", path)
	}
	if err := c.withinPathScope(path); err != nil {
		return err
	}
	return c.rights.AllowsWrite(path)
}

func (c Capability) AllowsExec(program string) error {
	if !c.hasKind(KindExecute) {
		return fmt.Errorf("denied execute %q: the capability has no execute permission", program)
	}
	return c.rights.AllowsExec(program)
}

func (c Capability) hasKind(kind Kind) bool {
	for _, existing := range c.kinds {
		if existing == kind {
			return true
		}
	}
	return false
}

func (c Capability) withinPathScope(path string) error {
	if c.scope.PathPrefix == "" {
		return nil
	}
	normalized, err := normalizePrefix(path)
	if err != nil {
		return err
	}
	if err := prefixWithin(c.scope.PathPrefix, normalized); err != nil {
		return fmt.Errorf("denied path %q: %v", path, err)
	}
	return nil
}
