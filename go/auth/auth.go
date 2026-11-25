package auth

import "fmt"

const unlimitedBudget = -1

type Rights struct {
	read     []string
	write    []string
	exec     []string
	net      bool
	maxBytes int64
	maxAtoms int
}

type Options struct {
	Read     []string
	Write    []string
	Exec     []string
	Net      bool
	MaxBytes int64
	MaxAtoms int
}

func Grant(opts Options) (Rights, error) {
	if opts.MaxBytes < unlimitedBudget {
		return Rights{}, fmt.Errorf("invalid grant: MaxBytes=%d must be -1 (no limit), 0 (no writes), or a positive number", opts.MaxBytes)
	}
	if opts.MaxAtoms < unlimitedBudget {
		return Rights{}, fmt.Errorf("invalid grant: MaxAtoms=%d must be -1 (no limit), 0 (no exec), or a positive number", opts.MaxAtoms)
	}
	for _, pattern := range opts.Read {
		if _, ok := parsePattern(pattern); !ok {
			return Rights{}, fmt.Errorf("invalid grant: read path pattern %q is not a valid world-root-relative pattern", pattern)
		}
	}
	for _, pattern := range opts.Write {
		if _, ok := parsePattern(pattern); !ok {
			return Rights{}, fmt.Errorf("invalid grant: write path pattern %q is not a valid world-root-relative pattern", pattern)
		}
	}
	for _, program := range opts.Exec {
		if !validExecName(program) {
			return Rights{}, fmt.Errorf("invalid grant: program name %q must be a bare name with no path separators", program)
		}
	}
	return Rights{
		read: cloneStrings(opts.Read), write: cloneStrings(opts.Write), exec: cloneStrings(opts.Exec),
		net: opts.Net, maxBytes: opts.MaxBytes, maxAtoms: opts.MaxAtoms,
	}, nil
}
