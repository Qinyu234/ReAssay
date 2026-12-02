package fsops

import "strings"

// containsFold reports whether s contains sub, ASCII case-insensitively. It avoids
// allocating a lowered copy on the error paths that use it.
func containsFold(s, sub string) bool {
	if len(sub) > len(s) {
		return false
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if strings.EqualFold(s[i:i+len(sub)], sub) {
			return true
		}
	}
	return false
}

// isAncestor reports whether dir is a proper ancestor of name on component
// boundaries, so "a/bc" is not an ancestor of "a/b".
func isAncestor(dir, name string) bool {
	if dir == "" || dir == name {
		return false
	}
	return strings.HasPrefix(name, dir+"/")
}

// hasTrailingSlash reports whether the caller wrote a trailing separator. A doubled
// slash needs no special case: the Guard already rejects it as an empty component, so
// by the time this matters only a single trailing separator can remain.
func hasTrailingSlash(p string) bool {
	return strings.HasSuffix(p, "/") || strings.HasSuffix(p, "\\")
}

// isCrossDevice reports a rename that cannot cross a filesystem boundary.
//
// Portable Go does not expose EXDEV or ERROR_NOT_SAME_DEVICE as a sentinel, so the
// message is the only signal. The match is deliberately narrow: a false negative
// degrades to ErrIO, which is still a refusal, and never to a silent
// copy-plus-unlink (research item 20 forbids that collapse).
func isCrossDevice(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return containsFold(s, "cross-device") ||
		containsFold(s, "not same device") ||
		containsFold(s, "different disk")
}
