package perm

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func normalizePrefix(prefix string) (string, error) {
	if prefix == "" {
		return "", nil
	}
	if !utf8.ValidString(prefix) {
		return "", fmt.Errorf("invalid scope: the path prefix is not valid UTF-8")
	}
	if strings.HasPrefix(prefix, "/") {
		return "", fmt.Errorf("invalid scope: the path prefix %q must be relative to the world root", prefix)
	}
	if strings.ContainsAny(prefix, `\:`) {
		return "", fmt.Errorf("invalid scope: the path prefix %q must not contain backslashes or colons", prefix)
	}
	if strings.IndexFunc(prefix, unicode.IsControl) >= 0 {
		return "", fmt.Errorf("invalid scope: the path prefix %q contains control characters", prefix)
	}
	trimmed := strings.TrimRight(prefix, "/")
	if trimmed == "" {
		return "", fmt.Errorf("invalid scope: the path prefix %q is empty", prefix)
	}
	segments := strings.Split(trimmed, "/")
	for _, segment := range segments {
		switch segment {
		case "", ".", "..":
			return "", fmt.Errorf("invalid scope: the path prefix %q contains an empty, . or .. path segment", prefix)
		}
	}
	return strings.Join(segments, "/"), nil
}

func scopeWithin(parent, child Scope) error {
	parent, err := normalizeScope(parent)
	if err != nil {
		return err
	}
	child, err = normalizeScope(child)
	if err != nil {
		return err
	}
	if err := idWithin("workspace", parent.WorkspaceID, child.WorkspaceID); err != nil {
		return err
	}
	if err := idWithin("session", parent.SessionID, child.SessionID); err != nil {
		return err
	}
	if err := idWithin("configuration", parent.ConfigurationID, child.ConfigurationID); err != nil {
		return err
	}
	return prefixWithin(parent.PathPrefix, child.PathPrefix)
}

func idWithin(label, parent, child string) error {
	if parent == "" {
		return nil
	}
	if child == "" {
		return fmt.Errorf("permission escalation: the %s scope is empty; the parent scope is %q", label, parent)
	}
	if child != parent {
		return fmt.Errorf("permission escalation: the %s scope %q is not within the parent scope %q", label, child, parent)
	}
	return nil
}

func prefixWithin(parent, child string) error {
	if parent == "" {
		return nil
	}
	if child == parent {
		return nil
	}
	parentSegments := strings.Split(parent, "/")
	childSegments := strings.Split(child, "/")
	if len(childSegments) < len(parentSegments) {
		return fmt.Errorf("permission escalation: the path scope %q is wider than the parent path scope %q", child, parent)
	}
	for i := range parentSegments {
		if childSegments[i] != parentSegments[i] {
			return fmt.Errorf("permission escalation: the path scope %q is not within the parent path scope %q", child, parent)
		}
	}
	return nil
}
