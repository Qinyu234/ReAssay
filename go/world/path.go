package world

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrInvalidPath        = errors.New("invalid subtree path")
	ErrEscapes            = errors.New("path escapes subtree")
	ErrNotRegular         = errors.New("target is not a subtree-regular file")
	ErrNotVisible         = errors.New("path is not visible")
	ErrCaseCollision      = errors.New("path collides with an existing name that differs only by case")
	ErrRenameTargetExists = errors.New("rename destination already present")
)

func (w *World) resolve(relative string, createParents bool) (string, error) {
	if relative == "" || filepath.IsAbs(relative) || hasVolume(relative) ||
		strings.HasPrefix(relative, "/") || strings.HasPrefix(relative, `\`) {
		return "", ErrInvalidPath
	}
	parts := strings.Split(relative, "/")
	for _, part := range parts {
		if !validSegment(part) {
			return "", ErrInvalidPath
		}
	}

	current := w.root
	for index, part := range parts {
		last := index == len(parts)-1
		next := filepath.Join(current, part)

		info, err := os.Lstat(next)
		switch {
		case err == nil:
			names, err := w.directoryNames(current)
			if err != nil {
				return "", err
			}
			exact, folded := names.lookup(part)
			if !exact {
				return "", caseCollision(part, folded)
			}
			if isLinkInfo(info) {
				return "", linkError(part)
			}
			if last {
				if info.IsDir() || info.Mode().IsRegular() {
					return next, nil
				}
				return "", ErrNotRegular
			}
			if !info.IsDir() {
				return "", ErrInvalidPath
			}
			current = next

		case errors.Is(err, fs.ErrNotExist):
			names, nameErr := w.directoryNames(current)
			if nameErr != nil {
				return "", nameErr
			}
			exact, folded := names.lookup(part)
			if exact {
				return "", fmt.Errorf("%w: %s appeared while resolving", fs.ErrNotExist, part)
			}
			if folded != "" {
				return "", caseCollision(part, folded)
			}
			if last {
				return next, nil
			}
			if !createParents {
				return "", err
			}
			if err := os.Mkdir(next, 0o755); err != nil {
				return "", err
			}
			w.invalidateNames()
			current = next

		default:
			return "", err
		}
	}
	return current, nil
}

type cachedNames struct {
	modTime time.Time
	exact   map[string]struct{}
	folded  map[string]string
}

func (w *World) directoryNames(dir string) (*cachedNames, error) {
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if isLinkInfo(info) {
		return nil, linkError(dir)
	}
	if !info.IsDir() {
		return nil, ErrInvalidPath
	}
	modTime := info.ModTime()

	w.nameMu.Lock()
	cached := w.names[dir]
	w.nameMu.Unlock()
	if cached != nil && cached.modTime.Equal(modTime) {
		return cached, nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := &cachedNames{
		modTime: modTime,
		exact:   make(map[string]struct{}, len(entries)),
		folded:  make(map[string]string, len(entries)),
	}
	for _, entry := range entries {
		name := entry.Name()
		names.exact[name] = struct{}{}
		key := strings.ToLower(name)
		if _, ok := names.folded[key]; !ok {
			names.folded[key] = name
		}
	}
	after, err := os.Lstat(dir)
	if err == nil && after.ModTime().Equal(modTime) {
		w.nameMu.Lock()
		w.names[dir] = names
		w.nameMu.Unlock()
	}
	return names, nil
}

func (c *cachedNames) lookup(name string) (exact bool, folded string) {
	if _, ok := c.exact[name]; ok {
		return true, name
	}
	if candidate, ok := c.folded[strings.ToLower(name)]; ok && strings.EqualFold(candidate, name) {
		return false, candidate
	}
	return false, ""
}

func (w *World) invalidateNames() {
	w.nameMu.Lock()
	clear(w.names)
	w.nameMu.Unlock()
}

func caseCollision(requested, actual string) error {
	if actual == "" {
		actual = "<unknown>"
	}
	return fmt.Errorf("%w: %w: %q differs only by case from existing %q",
		fs.ErrNotExist, ErrCaseCollision, requested, actual)
}

func linkError(part string) error {
	return fmt.Errorf("%w: symlinks and junctions are outside the world: %q", ErrEscapes, part)
}

func isLinkMode(mode os.FileMode) bool {
	return mode&os.ModeSymlink != 0 || mode&os.ModeIrregular != 0
}

func isLinkInfo(info os.FileInfo) bool { return isLinkMode(info.Mode()) }

func ValidSegment(part string) bool { return validSegment(part) }

func validSegment(part string) bool {
	if part == "" || part == "." || part == ".." {
		return false
	}
	if strings.HasPrefix(part, ".") {
		return false
	}
	if strings.ContainsAny(part, `\/:`) {
		return false
	}
	if !utf8.ValidString(part) {
		return false
	}
	if strings.IndexFunc(part, unicode.IsControl) >= 0 {
		return false
	}
	if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
		return false
	}
	if looksLikeShortName(part) {
		return false
	}
	return !reservedName(part)
}

func looksLikeShortName(part string) bool {
	tilde := strings.LastIndexByte(part, '~')
	if tilde < 0 {
		return false
	}
	rest := part[tilde+1:]
	digits := 0
	for digits < len(rest) && rest[digits] >= '0' && rest[digits] <= '9' {
		digits++
	}
	if digits == 0 {
		return false
	}
	return digits == len(rest) || rest[digits] == '.'
}

func reservedName(name string) bool {
	upper := strings.ToUpper(name)
	stem, _, _ := strings.Cut(upper, ".")
	switch stem {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	if len(stem) == 4 {
		prefix := stem[:3]
		if (prefix == "COM" || prefix == "LPT") && stem[3] >= '1' && stem[3] <= '9' {
			return true
		}
	}
	return false
}

func hasVolume(path string) bool {
	return len(path) >= 2 && path[1] == ':'
}

func checkRegular(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || isLinkInfo(info) {
		return ErrNotRegular
	}
	links, err := linkCount(path, info)
	if err != nil {
		return err
	}
	if links > 1 {
		return ErrNotRegular
	}
	return nil
}

func mkdirParentError(relative string) error {
	return fmt.Errorf("mkdir: %s: parent directory missing (bash needs mkdir -p)", relative)
}
