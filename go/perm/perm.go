package perm

import "reassay/auth"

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
