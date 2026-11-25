package perm

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

func knownKind(kind Kind) bool {
	switch kind {
	case KindRead, KindWrite, KindExecute, KindConfigure, KindDelegate:
		return true
	default:
		return false
	}
}

func normalizeKinds(kinds []Kind, delegate bool) ([]Kind, bool, error) {
	seen := make(map[Kind]bool, len(kinds)+1)
	normalized := make([]Kind, 0, len(kinds)+1)
	for _, kind := range kinds {
		if !knownKind(kind) {
			return nil, false, fmt.Errorf("invalid grant: unknown permission kind %q", kind)
		}
		if kind == KindDelegate && !delegate {
			return nil, false, fmt.Errorf("invalid grant: requesting the delegate kind requires Delegate to be set")
		}
		if !seen[kind] {
			seen[kind] = true
			normalized = append(normalized, kind)
		}
	}
	if delegate && !seen[KindDelegate] {
		seen[KindDelegate] = true
		normalized = append(normalized, KindDelegate)
	}
	sort.Slice(normalized, func(i, j int) bool { return normalized[i] < normalized[j] })
	return normalized, delegate, nil
}

func normalizeScope(scope Scope) (Scope, error) {
	workspace, err := normalizeID("workspace", scope.WorkspaceID)
	if err != nil {
		return Scope{}, err
	}
	session, err := normalizeID("session", scope.SessionID)
	if err != nil {
		return Scope{}, err
	}
	configuration, err := normalizeID("configuration", scope.ConfigurationID)
	if err != nil {
		return Scope{}, err
	}
	path, err := normalizePrefix(scope.PathPrefix)
	if err != nil {
		return Scope{}, err
	}
	return Scope{
		WorkspaceID: workspace, PathPrefix: path,
		SessionID: session, ConfigurationID: configuration,
	}, nil
}

func normalizeID(label, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	if !utf8.ValidString(value) {
		return "", fmt.Errorf("invalid scope: %s is not valid UTF-8", label)
	}
	if strings.IndexFunc(value, unicode.IsControl) >= 0 {
		return "", fmt.Errorf("invalid scope: %s contains control characters", label)
	}
	return value, nil
}
