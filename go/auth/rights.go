package auth

import "fmt"

func (r Rights) Within(parent Rights) error {
	if r.equal(parent) {
		return nil
	}
	if r.maxBytes < unlimitedBudget || r.maxAtoms < unlimitedBudget {
		return fmt.Errorf("invalid rights: budget must be -1 (no limit), 0, or a positive number (MaxBytes=%d, MaxAtoms=%d)", r.maxBytes, r.maxAtoms)
	}
	if parent.maxBytes < unlimitedBudget || parent.maxAtoms < unlimitedBudget {
		return fmt.Errorf("invalid parent rights: budget must be -1 (no limit), 0, or a positive number (MaxBytes=%d, MaxAtoms=%d)", parent.maxBytes, parent.maxAtoms)
	}
	if err := pathsWithin(r.read, parent.read, "read"); err != nil {
		return err
	}
	if err := pathsWithin(r.write, parent.write, "write"); err != nil {
		return err
	}
	if err := execWithin(r.exec, parent.exec); err != nil {
		return err
	}
	if r.net && !parent.net {
		return fmt.Errorf("permission escalation: network egress cannot go from disabled to enabled")
	}
	if err := checkBudgetWithin("write budget", r.maxBytes, parent.maxBytes); err != nil {
		return err
	}
	if err := checkBudgetWithin("atom limit", int64(r.maxAtoms), int64(parent.maxAtoms)); err != nil {
		return err
	}
	return nil
}

func checkBudgetWithin(label string, child, parent int64) error {
	switch {
	case parent == unlimitedBudget:
		return nil
	case child == unlimitedBudget:
		return fmt.Errorf("permission escalation: child %s is unlimited (-1) but the parent limit is %d", label, parent)
	case child > parent:
		return fmt.Errorf("permission escalation: %s %d exceeds the parent limit %d", label, child, parent)
	}
	return nil
}

func Attenuate(parent, child Rights) (Rights, error) {
	if err := child.Within(parent); err != nil {
		return Rights{}, err
	}
	return Rights{
		read: cloneStrings(child.read), write: cloneStrings(child.write), exec: cloneStrings(child.exec),
		net: child.net, maxBytes: child.maxBytes, maxAtoms: child.maxAtoms,
	}, nil
}

func (r Rights) MaxBytes() int64 { return r.maxBytes }

func (r Rights) MaxAtoms() int { return r.maxAtoms }
