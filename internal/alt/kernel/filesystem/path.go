package filesystem

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path"
	"strings"
)

func ValidatePath(value string, allowDirectory bool) (string, error) {
	if value == "" || len(value) > 4096 || !fs.ValidPath(value) || strings.Contains(value, "\\") || strings.ContainsRune(value, '\x00') || strings.Contains(value, ":") || strings.ContainsAny(value, "*?[]") {
		return "", ErrPathUnsafe
	}
	if value != "." {
		for _, component := range strings.Split(value, "/") {
			if component == "" || component == "." || component == ".." || windowsReserved(component) {
				return "", ErrPathUnsafe
			}
		}
	}
	if !allowDirectory && value == "." {
		return "", ErrPathUnsafe
	}
	lower := strings.ToLower(value)
	if lower == ".reassay" || strings.HasPrefix(lower, ".reassay/") || lower == ".git/config" || strings.HasPrefix(lower, ".git/hooks/") || strings.HasPrefix(lower, ".env") || lower == ".git" || strings.HasPrefix(lower, ".git/") && !strings.HasPrefix(lower, ".git/refs/") && !strings.HasPrefix(lower, ".git/objects/") && !strings.HasPrefix(lower, ".git/heads/") {
		return "", ErrPathUnsafe
	}
	cleaned := path.Clean(value)
	if cleaned != value {
		return "", ErrPathUnsafe
	}
	return cleaned, nil
}

func windowsReserved(value string) bool {
	if strings.HasSuffix(value, ".") || strings.HasSuffix(value, " ") {
		return true
	}
	base := strings.ToUpper(value)
	if dot := strings.IndexByte(base, '.'); dot >= 0 {
		base = base[:dot]
	}
	if base == "CON" || base == "PRN" || base == "AUX" || base == "NUL" || base == "CONIN$" || base == "CONOUT$" {
		return true
	}
	if len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) && base[3] >= '1' && base[3] <= '9' {
		return true
	}
	return false
}

func (e *Engine) resolvePath(value string, allowDirectory bool) (string, error) {
	cleaned, err := ValidatePath(value, allowDirectory)
	if err != nil {
		return "", err
	}
	if cleaned == "." {
		return e.cwd, nil
	}
	if e.cwd == "" || e.cwd == "." {
		return cleaned, nil
	}
	if path.IsAbs(cleaned) {
		return "", ErrPathUnsafe
	}
	return path.Join(e.cwd, cleaned), nil
}

func (e *Engine) checkPath(relative string, allowMissing bool) error {
	if relative == "." {
		info, err := e.root.Lstat(".")
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return ErrPathUnsafe
		}
		return nil
	}
	components := strings.Split(relative, "/")
	for index := 0; index < len(components); index++ {
		prefix := strings.Join(components[:index+1], "/")
		info, err := e.root.Lstat(prefix)
		if errors.Is(err, fs.ErrNotExist) {
			if !allowMissing || index != len(components)-1 {
				return ErrNotFound
			}
			return nil
		}
		if err != nil {
			return ErrPathUnsafe
		}
		if info.Mode()&os.ModeSymlink != 0 || info.Mode()&os.ModeDevice != 0 || info.Mode()&os.ModeNamedPipe != 0 || info.Mode()&os.ModeSocket != 0 {
			return ErrPathUnsafe
		}
		if index < len(components)-1 && !info.IsDir() {
			return ErrPathUnsafe
		}
	}
	return nil
}

func (e *Engine) State(relative string) (PathState, error) {
	cleaned, err := e.resolvePath(relative, true)
	if err != nil {
		return PathState{}, err
	}
	return e.state(cleaned)
}

func (e *Engine) state(relative string) (PathState, error) {
	cleaned, err := ValidatePath(relative, true)
	if err != nil {
		return PathState{}, err
	}
	if err := e.checkPath(cleaned, true); err != nil {
		if errors.Is(err, ErrNotFound) {
			return PathState{Path: displayPath(cleaned), Exists: false, Kind: "missing"}, nil
		}
		return PathState{}, err
	}
	info, err := e.root.Lstat(cleaned)
	if errors.Is(err, fs.ErrNotExist) {
		return PathState{Path: displayPath(cleaned), Exists: false, Kind: "missing"}, nil
	}
	if err != nil {
		return PathState{}, err
	}
	state := PathState{Path: displayPath(cleaned), Exists: true, Kind: fileKind(info), Size: info.Size(), Mode: uint32(info.Mode().Perm())}
	if info.Mode().IsRegular() {
		data, err := e.root.ReadFile(cleaned)
		if err != nil {
			return PathState{}, err
		}
		if len(data) > 8<<20 {
			return PathState{}, ErrTooLarge
		}
		digest := sha256.Sum256(data)
		state.SHA256 = hex.EncodeToString(digest[:])
	}
	return state, nil
}

func fileKind(info fs.FileInfo) string {
	switch {
	case info.Mode().IsRegular():
		return "file"
	case info.IsDir():
		return "directory"
	case info.Mode()&os.ModeSymlink != 0:
		return "symlink"
	default:
		return "special"
	}
}

func displayPath(value string) string {
	if value == "." || value == "" {
		return "."
	}
	return value
}

func stateEqual(left, right PathState) bool {
	left.Path = ""
	right.Path = ""
	return left == right
}
