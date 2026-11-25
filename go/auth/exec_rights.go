package auth

import "fmt"

func (r Rights) AllowsExec(program string) error {
	if len(r.exec) == 0 {
		return fmt.Errorf("exec denied for %q: this session has no exec rights", program)
	}
	if r.maxAtoms == 0 {
		return fmt.Errorf("exec denied for %q: this session's atom budget is 0 (0 means no exec)", program)
	}
	if r.maxAtoms < unlimitedBudget {
		return fmt.Errorf("exec denied for %q: this session's atom budget %d is invalid", program, r.maxAtoms)
	}
	if !validExecName(program) {
		return fmt.Errorf("exec denied for %q: the program name must be a bare name with no path separators", program)
	}
	if !containsString(r.exec, program) {
		return fmt.Errorf("exec denied for %q: not in this session's executable list %s", program, formatList(r.exec))
	}
	return nil
}

func (r Rights) equal(other Rights) bool {
	return r.net == other.net &&
		r.maxBytes == other.maxBytes &&
		r.maxAtoms == other.maxAtoms &&
		equalStrings(r.read, other.read) &&
		equalStrings(r.write, other.write) &&
		equalStrings(r.exec, other.exec)
}
