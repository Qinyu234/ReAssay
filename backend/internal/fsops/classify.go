package fsops

import "strings"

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

func isAncestor(dir, name string) bool {
	if dir == "" || dir == name {
		return false
	}
	return strings.HasPrefix(name, dir+"/")
}

func hasTrailingSlash(p string) bool {
	return strings.HasSuffix(p, "/") || strings.HasSuffix(p, "\\")
}

func isCrossDevice(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return containsFold(s, "cross-device") ||
		containsFold(s, "not same device") ||
		containsFold(s, "different disk")
}
