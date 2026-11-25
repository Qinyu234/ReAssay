package auth

import "fmt"

func pathsWithin(child, parent []string, kind string) error {
	for _, pattern := range child {
		childSegments, ok := parsePattern(pattern)
		if !ok {
			return fmt.Errorf("invalid rights: %s path pattern %q is not a valid world-root-relative pattern", kind, pattern)
		}
		covered := false
		for _, candidate := range parent {
			parentSegments, ok := parsePattern(candidate)
			if !ok {
				continue
			}
			if patternCovers(parentSegments, childSegments) {
				covered = true
				break
			}
		}
		if !covered {
			return fmt.Errorf("permission escalation: %s path pattern %q is not covered by parent rights %s", kind, pattern, formatList(parent))
		}
	}
	return nil
}

func execWithin(child, parent []string) error {
	for _, program := range child {
		if !validExecName(program) {
			return fmt.Errorf("invalid rights: program name %q in exec rights must be a bare name with no path separators", program)
		}
		if !containsString(parent, program) {
			return fmt.Errorf("permission escalation: program %q is not in the parent's executable list %s", program, formatList(parent))
		}
	}
	return nil
}
