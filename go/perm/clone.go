package perm

import "reassay/auth"

func cloneCapability(c Capability) Capability {
	c.kinds = cloneKinds(c.kinds)
	c.opts = cloneAuthOptions(c.opts)
	return c
}

func removeKind(kinds []Kind, remove Kind) []Kind {
	if len(kinds) == 0 {
		return kinds
	}
	kept := make([]Kind, 0, len(kinds))
	for _, kind := range kinds {
		if kind != remove {
			kept = append(kept, kind)
		}
	}
	if len(kept) == 0 {
		return nil
	}
	return kept
}

func cloneKinds(kinds []Kind) []Kind {
	if kinds == nil {
		return nil
	}
	cloned := make([]Kind, len(kinds))
	copy(cloned, kinds)
	return cloned
}

func cloneAuthOptions(opts auth.Options) auth.Options {
	return auth.Options{
		Read: cloneStrings(opts.Read), Write: cloneStrings(opts.Write), Exec: cloneStrings(opts.Exec),
		Net: opts.Net, MaxBytes: opts.MaxBytes, MaxAtoms: opts.MaxAtoms,
	}
}

func cloneStrings(values []string) []string {
	if values == nil {
		return nil
	}
	cloned := make([]string, len(values))
	copy(cloned, values)
	return cloned
}
