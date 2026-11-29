package filesystem

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"reassay/internal/kernel/access"
	"reassay/internal/kernel/id"
)

const (
	maxFileBytes    int64  = 8 << 20
	defaultFileMode uint32 = 0644
	defaultDirMode  uint32 = 0755
)

const (
	inverseRemove     = "remove"
	inverseRestore    = "restore"
	inverseTruncate   = "truncate"
	inverseRenameBack = "rename_back"
	inverseRemoveCopy = "remove_copy"
)

type host struct {
	root    *os.Root
	rootDir string
	dataDir string
}

type statResult struct {
	State PathState `json:"state"`
}

type catResult struct {
	Text  string `json:"text"`
	Bytes int64  `json:"bytes"`
}

type mutationResult struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
}

type lsEntry struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	Size int64  `json:"size"`
	Mode uint32 `json:"mode"`
}

func openHost(rootDir, dataDir string) (*host, error) {
	if rootDir == "" || dataDir == "" {
		return nil, fmt.Errorf("%w: root and data directories are required", ErrInvalidRoot)
	}
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, fmt.Errorf("%w: resolve root: %w", ErrInvalidRoot, sanitizeIOError(err))
	}
	canonical, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return nil, fmt.Errorf("%w: canonicalize root: %w", ErrInvalidRoot, sanitizeIOError(err))
	}
	info, err := os.Stat(canonical)
	if err != nil {
		return nil, fmt.Errorf("%w: inspect root: %w", ErrInvalidRoot, sanitizeIOError(err))
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%w: root is not a directory", ErrInvalidRoot)
	}
	if unsafeFileInfo(info) {
		return nil, fmt.Errorf("%w: root is a special file", ErrInvalidRoot)
	}
	root, err := os.OpenRoot(canonical)
	if err != nil {
		return nil, fmt.Errorf("%w: open root: %w", ErrInvalidRoot, sanitizeIOError(err))
	}
	absData, err := filepath.Abs(dataDir)
	if err != nil {
		_ = root.Close()
		return nil, fmt.Errorf("workspace: resolve data directory: %w", sanitizeIOError(err))
	}
	return &host{root: root, rootDir: canonical, dataDir: absData}, nil
}

func (h *host) close() error {
	if h == nil || h.root == nil {
		return nil
	}
	err := h.root.Close()
	h.root = nil
	return sanitizeIOError(err)
}

func (h *host) ensureOpen() error {
	if h == nil || h.root == nil {
		return errors.New("workspace: host is closed")
	}
	return nil
}

func sanitizeIOError(err error) error {
	for err != nil {
		var pathErr *os.PathError
		var linkErr *os.LinkError
		var cause error
		switch {
		case errors.As(err, &pathErr):
			cause = pathErr.Err
		case errors.As(err, &linkErr):
			cause = linkErr.Err
		default:
			return err
		}
		if cause == nil || cause == err {
			return err
		}
		err = cause
	}
	return nil
}

func validateRel(path string) error {
	if path == "" {
		return fmt.Errorf("%w: empty path", ErrPathUnsafe)
	}
	if !access.GuardPath(path) {
		return fmt.Errorf("%w: path is outside the writable surface", ErrPathUnsafe)
	}
	if strings.IndexByte(path, 0) >= 0 {
		return fmt.Errorf("%w: path contains NUL", ErrPathUnsafe)
	}
	if strings.Contains(path, "\\") {
		return fmt.Errorf("%w: path must use forward slashes", ErrPathUnsafe)
	}
	if strings.HasPrefix(path, "/") {
		return fmt.Errorf("%w: path is absolute", ErrPathUnsafe)
	}
	if strings.HasSuffix(path, "/") {
		return fmt.Errorf("%w: path ends with a slash", ErrPathUnsafe)
	}
	if len(path) >= 2 && isASCIILetter(path[0]) && path[1] == ':' {
		return fmt.Errorf("%w: path contains a volume name", ErrPathUnsafe)
	}
	for _, component := range strings.Split(path, "/") {
		if component == "" || component == "." || component == ".." {
			return fmt.Errorf("%w: invalid path component %q", ErrPathUnsafe, component)
		}
		if reservedDeviceName(component) {
			return fmt.Errorf("%w: reserved device name %q", ErrPathUnsafe, component)
		}
		for i := 0; i < len(component); i++ {
			c := component[i]
			if forbiddenPathChar(c) || c < 0x20 || c == 0x7f {
				return fmt.Errorf("%w: forbidden character in path", ErrPathUnsafe)
			}
		}
	}
	if !filepath.IsLocal(filepath.FromSlash(path)) {
		return fmt.Errorf("%w: path is not local to the root", ErrPathUnsafe)
	}
	return nil
}

func unsafeFileInfo(info os.FileInfo) bool {
	if info == nil {
		return true
	}
	if hasReparsePoint(info) {
		return true
	}
	mode := info.Mode()
	if mode&os.ModeSymlink != 0 {
		return true
	}
	return !mode.IsRegular() && !mode.IsDir()
}

func (h *host) lstatSafe(rel string) (os.FileInfo, error) {
	if err := h.ensureOpen(); err != nil {
		return nil, err
	}
	if err := validateRel(rel); err != nil {
		return nil, err
	}
	parts := strings.Split(rel, "/")
	for i, part := range parts {
		prefix := strings.Join(parts[:i+1], "/")
		info, err := h.root.Lstat(prefix)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil, nil
			}
			return nil, fmt.Errorf("workspace: inspect %q: %w", part, sanitizeIOError(err))
		}
		if i == len(parts)-1 {

			return info, nil
		}
		if unsafeFileInfo(info) {
			return nil, fmt.Errorf("%w: %q is not a regular file or directory", ErrPathUnsafe, prefix)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("%w: ancestor %q is not a directory", ErrPathUnsafe, prefix)
		}
	}
	return nil, nil
}

func (h *host) ensureParent(rel string) error {
	index := strings.LastIndexByte(rel, '/')
	if index < 0 {
		return nil
	}
	parent := rel[:index]
	info, err := h.lstatSafe(parent)
	if err != nil {
		return err
	}
	if info == nil {
		return fmt.Errorf("%w: parent directory %q does not exist", ErrNotFound, parent)
	}
	if unsafeFileInfo(info) || !info.IsDir() {
		return fmt.Errorf("%w: parent %q is not a safe directory", ErrPathUnsafe, parent)
	}
	return nil
}

func safeRegular(info os.FileInfo) bool {
	return info != nil && info.Mode().IsRegular() && !unsafeFileInfo(info)
}

func (h *host) fingerprint(rel string) (PathState, error) {
	info, err := h.lstatSafe(rel)
	if err != nil {
		return PathState{}, err
	}
	if info == nil {
		return PathState{Exists: false, Kind: "absent"}, nil
	}
	if unsafeFileInfo(info) {
		return PathState{
			Exists: true,
			Kind:   "other",
			Mode:   uint32(info.Mode().Perm()),
		}, fmt.Errorf("%w: %q is a special file", ErrPathUnsafe, rel)
	}
	mode := uint32(info.Mode().Perm())
	if info.IsDir() {
		return PathState{Exists: true, Kind: "dir", Mode: mode}, nil
	}
	if !info.Mode().IsRegular() {
		return PathState{Exists: true, Kind: "other", Mode: mode},
			fmt.Errorf("%w: %q is not a regular file", ErrPathUnsafe, rel)
	}
	digest, size, err := h.hashFile(rel, maxFileBytes)
	if err != nil {
		return PathState{}, err
	}
	return PathState{
		Exists: true,
		Kind:   "file",
		Size:   size,
		Mode:   mode,
		SHA256: digest,
	}, nil
}

func (h *host) hashFile(rel string, limit int64) (string, int64, error) {
	f, err := h.root.Open(rel)
	if err != nil {
		return "", 0, fmt.Errorf("workspace: open %q: %w", rel, sanitizeIOError(err))
	}
	hasher := sha256.New()
	n, copyErr := io.Copy(hasher, io.LimitReader(f, limit+1))
	closeErr := f.Close()
	if copyErr != nil {
		return "", 0, fmt.Errorf("workspace: read %q: %w", rel, sanitizeIOError(copyErr))
	}
	if closeErr != nil {
		return "", 0, fmt.Errorf("workspace: close %q: %w", rel, sanitizeIOError(closeErr))
	}
	if n > limit {
		return "", 0, fmt.Errorf("%w: %q exceeds the size limit", ErrTooLarge, rel)
	}
	return hex.EncodeToString(hasher.Sum(nil)), n, nil
}

func (h *host) readFileBytes(rel string) ([]byte, error) {
	f, err := h.root.Open(rel)
	if err != nil {
		return nil, fmt.Errorf("workspace: open %q: %w", rel, sanitizeIOError(err))
	}
	data, readErr := io.ReadAll(io.LimitReader(f, maxFileBytes+1))
	closeErr := f.Close()
	if readErr != nil {
		return nil, fmt.Errorf("workspace: read %q: %w", rel, sanitizeIOError(readErr))
	}
	if closeErr != nil {
		return nil, fmt.Errorf("workspace: close %q: %w", rel, sanitizeIOError(closeErr))
	}
	if int64(len(data)) > maxFileBytes {
		return nil, fmt.Errorf("%w: %q exceeds the size limit", ErrTooLarge, rel)
	}
	return data, nil
}

func (h *host) hashWithSuffix(rel string, prefixLen int64, suffix []byte) (string, error) {
	f, err := h.root.Open(rel)
	if err != nil {
		return "", fmt.Errorf("workspace: open %q: %w", rel, sanitizeIOError(err))
	}
	hasher := sha256.New()
	n, copyErr := io.Copy(hasher, io.LimitReader(f, prefixLen+1))
	closeErr := f.Close()
	if copyErr != nil {
		return "", fmt.Errorf("workspace: read %q: %w", rel, sanitizeIOError(copyErr))
	}
	if closeErr != nil {
		return "", fmt.Errorf("workspace: close %q: %w", rel, sanitizeIOError(closeErr))
	}
	if n != prefixLen {
		return "", fmt.Errorf("%w: %q changed while preparing", ErrConflict, rel)
	}
	_, _ = hasher.Write(suffix)
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func sha256Hex(data []byte) string {
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func statesEqual(a, b PathState) bool {
	if a.Exists != b.Exists {
		return false
	}
	if !a.Exists {
		return true
	}
	return a.Kind == b.Kind && a.Size == b.Size && a.Mode == b.Mode && a.SHA256 == b.SHA256
}

func validID(value string) bool {
	index := strings.IndexByte(value, '_')
	if index <= 0 {
		return false
	}
	return id.IsValid(value, value[:index])
}

func backupEvidenceRel(operationID, atomID string) string {
	return "workspace-backups/" + operationID + "/" + atomID
}

func quarantineEvidenceRel(operationID, atomID string) string {
	return "workspace-quarantine/" + operationID + "/" + atomID
}

func validateEvidenceRel(rel string) error {
	parts := strings.Split(rel, "/")
	if len(parts) != 3 {
		return fmt.Errorf("%w: invalid evidence path", ErrPathUnsafe)
	}
	if parts[0] != "workspace-backups" && parts[0] != "workspace-quarantine" {
		return fmt.Errorf("%w: invalid evidence directory", ErrPathUnsafe)
	}
	if !validID(parts[1]) || !validID(parts[2]) {
		return fmt.Errorf("%w: invalid evidence identifiers", ErrPathUnsafe)
	}
	return nil
}

func (h *host) evidenceAbs(rel string) (string, error) {
	if err := validateEvidenceRel(rel); err != nil {
		return "", err
	}
	return filepath.Join(h.dataDir, filepath.FromSlash(rel)), nil
}

func (h *host) ensureEvidenceDir(relDir string) error {
	parts := strings.Split(relDir, "/")
	if len(parts) != 2 || (parts[0] != "workspace-backups" && parts[0] != "workspace-quarantine") || !validID(parts[1]) {
		return fmt.Errorf("%w: invalid evidence directory", ErrPathUnsafe)
	}
	if err := os.MkdirAll(h.dataDir, 0700); err != nil {
		return fmt.Errorf("workspace: create data directory: %w", sanitizeIOError(err))
	}
	if err := secureEvidencePath(h.dataDir, true); err != nil {
		return fmt.Errorf("workspace: secure data directory: %w", sanitizeIOError(err))
	}
	current := h.dataDir
	for _, part := range parts {
		current = filepath.Join(current, part)
		if err := os.Mkdir(current, 0700); err != nil && !errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("workspace: create evidence directory: %w", sanitizeIOError(err))
		}
		if err := secureEvidencePath(current, true); err != nil {
			return fmt.Errorf("workspace: secure evidence directory: %w", sanitizeIOError(err))
		}
	}
	if err := syncEvidenceDir(current); err != nil {
		return fmt.Errorf("workspace: sync evidence directory: %w", sanitizeIOError(err))
	}
	return nil
}

func (h *host) writeEvidence(rel string, data []byte) error {
	abs, err := h.evidenceAbs(rel)
	if err != nil {
		return err
	}
	if err := h.ensureEvidenceDir(rel[:strings.LastIndexByte(rel, '/')]); err != nil {
		return err
	}
	f, err := os.OpenFile(abs, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("workspace: create evidence: %w", sanitizeIOError(err))
	}
	writeErr := writeAll(f, data)
	if writeErr == nil {
		writeErr = f.Sync()
	}
	closeErr := f.Close()
	if writeErr == nil {
		writeErr = closeErr
	}
	if writeErr != nil {
		return fmt.Errorf("workspace: write evidence: %w", sanitizeIOError(writeErr))
	}
	if err := secureEvidencePath(abs, false); err != nil {
		return fmt.Errorf("workspace: secure evidence: %w", sanitizeIOError(err))
	}
	if err := syncEvidenceDir(filepath.Dir(abs)); err != nil {
		return fmt.Errorf("workspace: sync evidence: %w", sanitizeIOError(err))
	}
	return nil
}

func (h *host) readEvidence(rel string) ([]byte, error) {
	abs, err := h.evidenceAbs(rel)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(abs)
	if err != nil {
		return nil, fmt.Errorf("%w: evidence file is unavailable: %w", ErrUnresolved, sanitizeIOError(err))
	}
	if !info.Mode().IsRegular() || hasReparsePoint(info) {
		return nil, fmt.Errorf("%w: evidence is not a regular file", ErrUnresolved)
	}
	f, err := os.Open(abs)
	if err != nil {
		return nil, fmt.Errorf("%w: evidence file cannot be read: %w", ErrUnresolved, sanitizeIOError(err))
	}
	data, readErr := io.ReadAll(io.LimitReader(f, maxFileBytes+1))
	closeErr := f.Close()
	if readErr != nil || closeErr != nil {
		cause := readErr
		if cause == nil {
			cause = closeErr
		}
		return nil, fmt.Errorf("%w: evidence file read failed: %w", ErrUnresolved, sanitizeIOError(cause))
	}
	if int64(len(data)) > maxFileBytes {
		return nil, fmt.Errorf("%w: evidence exceeds the size limit", ErrTooLarge)
	}
	return data, nil
}

func (h *host) consumeEvidence(rel string) error {
	abs, err := h.evidenceAbs(rel)
	if err != nil {
		return err
	}
	if err := os.Remove(abs); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("workspace: remove consumed evidence: %w", sanitizeIOError(err))
	}
	return nil
}

func writeAll(w io.Writer, data []byte) error {
	n, err := w.Write(data)
	if err == nil && n != len(data) {
		return io.ErrShortWrite
	}
	return err
}

func (h *host) prepareInverse(operationID, atomID string, command Command, before PathState) (Inverse, error) {
	if err := h.ensureOpen(); err != nil {
		return Inverse{}, err
	}
	if !validID(operationID) || !validID(atomID) {
		return Inverse{}, fmt.Errorf("%w: invalid operation or atom ID", ErrInvalidCommand)
	}
	primary := command.Path
	if command.Name == "mv" || command.Name == "cp" {
		primary = command.TargetPath
	}
	if err := validateRel(primary); err != nil {
		return Inverse{}, err
	}
	current, err := h.fingerprint(primary)
	if err != nil {
		return Inverse{}, err
	}

	if command.Name != "mv" && !statesEqual(current, before) {
		return Inverse{}, fmt.Errorf("%w: before state for %q is not current", ErrConflict, primary)
	}

	inverse := Inverse{TargetPath: primary, Before: current}
	switch command.Name {
	case "sed", "echo", "tee", "truncate":
		return prepareExtendedInverse(h, operationID, atomID, command, before)
	case "mkdir":
		if current.Exists {
			return Inverse{}, fmt.Errorf("%w: mkdir target %q already exists", ErrConflict, primary)
		}
		if err := h.ensureParent(primary); err != nil {
			return Inverse{}, err
		}
		inverse.Kind = inverseRemove
		inverse.After = PathState{Exists: true, Kind: "dir", Mode: effectiveWorkspaceMode(defaultDirMode, true)}

	case "write":
		if current.Exists && current.Kind != "file" {
			return Inverse{}, fmt.Errorf("%w: write target %q is not a regular file", ErrPathUnsafe, primary)
		}
		if err := h.ensureParent(primary); err != nil {
			return Inverse{}, err
		}
		if int64(len(command.Text)) > maxFileBytes {
			return Inverse{}, fmt.Errorf("%w: write text", ErrTooLarge)
		}
		if !utf8.ValidString(command.Text) {
			return Inverse{}, fmt.Errorf("%w: write text is not UTF-8", ErrInvalidCommand)
		}
		mode := defaultFileMode
		if current.Kind == "file" {
			mode = current.Mode
			prior, err := h.readFileBytes(primary)
			if err != nil {
				return Inverse{}, err
			}
			rel := backupEvidenceRel(operationID, atomID)
			if err := h.writeEvidence(rel, prior); err != nil {
				return Inverse{}, err
			}
			inverse.Kind = inverseRestore
			inverse.Backup = rel
		} else {
			inverse.Kind = inverseRemove
		}
		data := []byte(command.Text)
		inverse.After = PathState{
			Exists: true,
			Kind:   "file",
			Size:   int64(len(data)),
			Mode:   effectiveWorkspaceMode(mode, false),
			SHA256: sha256Hex(data),
		}

	case "append":
		if current.Kind != "file" {
			return Inverse{}, fmt.Errorf("%w: append target %q is not a regular file", ErrPathUnsafe, primary)
		}
		if command.Text == "" {
			return Inverse{}, fmt.Errorf("%w: append text must not be empty", ErrInvalidCommand)
		}
		if !utf8.ValidString(command.Text) {
			return Inverse{}, fmt.Errorf("%w: append text is not UTF-8", ErrInvalidCommand)
		}
		if current.Size+int64(len(command.Text)) > maxFileBytes {
			return Inverse{}, fmt.Errorf("%w: append result", ErrTooLarge)
		}
		digest, err := h.hashWithSuffix(primary, current.Size, []byte(command.Text))
		if err != nil {
			return Inverse{}, err
		}
		inverse.Kind = inverseTruncate
		inverse.PreviousLen = current.Size
		inverse.After = PathState{
			Exists: true,
			Kind:   "file",
			Size:   current.Size + int64(len(command.Text)),
			Mode:   current.Mode,
			SHA256: digest,
		}

	case "rm":
		if current.Kind != "file" {
			return Inverse{}, fmt.Errorf("%w: rm target %q is not a regular file", ErrPathUnsafe, primary)
		}
		prior, err := h.readFileBytes(primary)
		if err != nil {
			return Inverse{}, err
		}
		rel := quarantineEvidenceRel(operationID, atomID)
		if err := h.writeEvidence(rel, prior); err != nil {
			return Inverse{}, err
		}
		inverse.Kind = inverseRestore
		inverse.Backup = rel
		inverse.After = PathState{Exists: false, Kind: "absent"}

	case "mv", "cp":
		source := command.SourcePath
		if err := validateRel(source); err != nil {
			return Inverse{}, err
		}
		if current.Exists {
			return Inverse{}, fmt.Errorf("%w: target %q already exists", ErrConflict, primary)
		}
		if err := h.ensureParent(primary); err != nil {
			return Inverse{}, err
		}
		sourceState, err := h.fingerprint(source)
		if err != nil {
			return Inverse{}, err
		}
		if sourceState.Kind != "file" {
			return Inverse{}, fmt.Errorf("%w: source %q is not a regular file", ErrPathUnsafe, source)
		}
		inverse.SourcePath = source
		if command.Name == "mv" {
			if !statesEqual(sourceState, before) {
				return Inverse{}, fmt.Errorf("%w: before state for %q is not current", ErrConflict, source)
			}
			inverse.Kind = inverseRenameBack
			inverse.Before = sourceState
			inverse.After = sourceState
		} else {
			data, err := h.readFileBytes(source)
			if err != nil {
				return Inverse{}, err
			}
			inverse.Kind = inverseRemoveCopy
			inverse.After = PathState{
				Exists: true,
				Kind:   "file",
				Size:   int64(len(data)),
				Mode:   effectiveWorkspaceMode(sourceState.Mode, false),
				SHA256: sha256Hex(data),
			}
		}

	default:
		return Inverse{}, fmt.Errorf("%w: %q has no inverse", ErrInvalidCommand, command.Name)
	}
	return inverse, nil
}

func (h *host) apply(command Command) (json.RawMessage, PathState, error) {
	if err := h.ensureOpen(); err != nil {
		return nil, PathState{}, err
	}
	switch command.Name {
	case "stat":
		state, err := h.fingerprint(command.Path)
		if err != nil {
			return nil, PathState{}, err
		}
		raw, err := jsonResult(statResult{State: state})
		if err != nil {
			return nil, state, err
		}
		if !state.Exists {
			return raw, state, fmt.Errorf("%w: %q", ErrNotFound, command.Path)
		}
		return raw, state, nil

	case "cat":
		state, err := h.fingerprint(command.Path)
		if err != nil {
			return nil, PathState{}, err
		}
		if state.Kind != "file" {
			return nil, state, fmt.Errorf("%w: cat requires a regular file", ErrPathUnsafe)
		}
		data, err := h.readFileBytes(command.Path)
		if err != nil {
			return nil, state, err
		}
		if !utf8.Valid(data) {
			return nil, state, fmt.Errorf("%w: cat requires UTF-8 content", ErrInvalidCommand)
		}
		raw, err := jsonResult(catResult{Text: string(data), Bytes: int64(len(data))})
		return raw, state, err

	case "ls":
		return h.applyList(command)

	case "mkdir", "write", "append", "rm", "mv", "cp":
		return h.applyMutation(command)

	case "sed", "echo", "tee", "truncate":
		return applyExtended(h, command)

	default:
		return nil, PathState{}, fmt.Errorf("%w: %q", ErrInvalidCommand, command.Name)
	}
}

func (h *host) applyList(command Command) (json.RawMessage, PathState, error) {
	state, err := h.fingerprint(command.Path)
	if err != nil {
		return nil, PathState{}, err
	}
	if !state.Exists {
		return nil, state, fmt.Errorf("%w: directory %q", ErrNotFound, command.Path)
	}
	if state.Kind != "dir" {
		return nil, state, fmt.Errorf("%w: ls requires a directory", ErrPathUnsafe)
	}
	dir, err := h.root.Open(command.Path)
	if err != nil {
		return nil, state, fmt.Errorf("workspace: open directory %q: %w", command.Path, sanitizeIOError(err))
	}
	entries, readErr := dir.ReadDir(-1)
	closeErr := dir.Close()
	if readErr != nil {
		return nil, state, fmt.Errorf("workspace: list %q: %w", command.Path, sanitizeIOError(readErr))
	}
	if closeErr != nil {
		return nil, state, fmt.Errorf("workspace: close directory %q: %w", command.Path, sanitizeIOError(closeErr))
	}
	if command.Long {
		items := make([]lsEntry, 0, len(entries))
		for _, entry := range entries {
			info, err := entry.Info()
			if err != nil {
				return nil, state, fmt.Errorf("workspace: inspect directory entry: %w", sanitizeIOError(err))
			}
			kind := "other"
			if !unsafeFileInfo(info) {
				switch {
				case info.IsDir():
					kind = "dir"
				case info.Mode().IsRegular():
					kind = "file"
				}
			}
			items = append(items, lsEntry{
				Name: entry.Name(),
				Kind: kind,
				Size: info.Size(),
				Mode: uint32(info.Mode().Perm()),
			})
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
		raw, err := jsonResult(struct {
			Entries []lsEntry `json:"entries"`
		}{Entries: items})
		return raw, state, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	raw, err := jsonResult(struct {
		Entries []string `json:"entries"`
	}{Entries: names})
	return raw, state, err
}

func (h *host) applyMutation(command Command) (json.RawMessage, PathState, error) {
	primary := command.Path
	if command.Name == "mv" || command.Name == "cp" {
		primary = command.TargetPath
	}
	var (
		count int64
		err   error
	)
	switch command.Name {
	case "mkdir":
		count, err = h.doMkdir(primary)
	case "write":
		count, err = h.doWrite(primary, command.Text)
	case "append":
		count, err = h.doAppend(primary, command.Text)
	case "rm":
		count, err = h.doRemove(primary)
	case "mv":
		count, err = h.doMove(command.SourcePath, primary)
	case "cp":
		count, err = h.doCopy(command.SourcePath, primary)
	default:
		err = fmt.Errorf("%w: %q", ErrInvalidCommand, command.Name)
	}

	state, stateErr := h.fingerprint(primary)
	if stateErr != nil {
		state = PathState{}
		if err == nil {
			err = stateErr
		}
	}
	if err != nil {
		return nil, state, err
	}
	raw, err := jsonResult(mutationResult{Path: primary, Bytes: count})
	if err != nil {
		return nil, state, err
	}
	return raw, state, nil
}

func (h *host) doMkdir(rel string) (int64, error) {
	if err := validateRel(rel); err != nil {
		return 0, err
	}
	if err := h.ensureParent(rel); err != nil {
		return 0, err
	}
	info, err := h.lstatSafe(rel)
	if err != nil {
		return 0, err
	}
	if info != nil {
		return 0, fmt.Errorf("%w: %q already exists", ErrConflict, rel)
	}
	if err := h.root.Mkdir(rel, os.FileMode(defaultDirMode)); err != nil {
		return 0, fmt.Errorf("workspace: mkdir %q: %w", rel, sanitizeIOError(err))
	}
	return 0, nil
}

func (h *host) doWrite(rel, text string) (int64, error) {
	if err := validateRel(rel); err != nil {
		return 0, err
	}
	if err := h.ensureParent(rel); err != nil {
		return 0, err
	}
	if int64(len(text)) > maxFileBytes {
		return 0, fmt.Errorf("%w: write text", ErrTooLarge)
	}
	if !utf8.ValidString(text) {
		return 0, fmt.Errorf("%w: write text is not UTF-8", ErrInvalidCommand)
	}
	mode := defaultFileMode
	info, err := h.lstatSafe(rel)
	if err != nil {
		return 0, err
	}
	if info != nil {
		if !safeRegular(info) {
			return 0, fmt.Errorf("%w: %q is not a regular file", ErrPathUnsafe, rel)
		}
		mode = uint32(info.Mode().Perm())
	}
	data := []byte(text)
	if err := h.writeReplacement(rel, data, mode); err != nil {
		return 0, err
	}
	return int64(len(data)), nil
}

func (h *host) doAppend(rel, text string) (int64, error) {
	if err := validateRel(rel); err != nil {
		return 0, err
	}
	if text == "" {
		return 0, fmt.Errorf("%w: append text must not be empty", ErrInvalidCommand)
	}
	if int64(len(text)) > maxFileBytes {
		return 0, fmt.Errorf("%w: append text", ErrTooLarge)
	}
	info, err := h.lstatSafe(rel)
	if err != nil {
		return 0, err
	}
	if info == nil {
		return 0, fmt.Errorf("%w: %q", ErrNotFound, rel)
	}
	if !safeRegular(info) {
		return 0, fmt.Errorf("%w: append requires a regular file", ErrPathUnsafe)
	}
	start := info.Size()
	if start+int64(len(text)) > maxFileBytes {
		return 0, fmt.Errorf("%w: append result", ErrTooLarge)
	}

	f, err := h.root.OpenFile(rel, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return 0, fmt.Errorf("workspace: open for append: %w", sanitizeIOError(err))
	}
	n, writeErr := f.Write([]byte(text))
	if writeErr == nil {
		writeErr = f.Sync()
	}
	closeErr := f.Close()
	if writeErr == nil {
		writeErr = closeErr
	}
	if writeErr == nil && n != len(text) {
		writeErr = io.ErrShortWrite
	}
	if writeErr != nil || n != len(text) {
		if recoveryErr := h.recoverTruncate(rel, start); recoveryErr != nil {
			return 0, fmt.Errorf("%w: append recovery failed: %v", ErrUnresolved, sanitizeIOError(recoveryErr))
		}
		if writeErr == nil {
			writeErr = io.ErrShortWrite
		}
		return 0, writeErr
	}
	return int64(n), nil
}

func (h *host) recoverTruncate(rel string, size int64) error {
	if err := h.truncateTo(rel, size); err != nil {
		return err
	}
	state, err := h.fingerprint(rel)
	if err != nil {
		return err
	}
	if state.Kind != "file" || state.Size != size {
		return errors.New("workspace: append rollback could not be confirmed")
	}
	return nil
}

func (h *host) doRemove(rel string) (int64, error) {
	if err := validateRel(rel); err != nil {
		return 0, err
	}
	info, err := h.lstatSafe(rel)
	if err != nil {
		return 0, err
	}
	if info == nil {
		return 0, fmt.Errorf("%w: %q", ErrNotFound, rel)
	}
	if !safeRegular(info) {
		return 0, fmt.Errorf("%w: rm requires a regular file", ErrPathUnsafe)
	}
	if err := h.root.Remove(rel); err != nil {
		return 0, fmt.Errorf("workspace: remove %q: %w", rel, sanitizeIOError(err))
	}
	return info.Size(), nil
}

func (h *host) doMove(source, target string) (int64, error) {
	if err := validateRel(source); err != nil {
		return 0, err
	}
	if err := validateRel(target); err != nil {
		return 0, err
	}
	if err := h.ensureParent(target); err != nil {
		return 0, err
	}
	sourceInfo, err := h.lstatSafe(source)
	if err != nil {
		return 0, err
	}
	if sourceInfo == nil {
		return 0, fmt.Errorf("%w: source %q", ErrNotFound, source)
	}
	if !safeRegular(sourceInfo) {
		return 0, fmt.Errorf("%w: mv requires a regular source file", ErrPathUnsafe)
	}
	targetInfo, err := h.lstatSafe(target)
	if err != nil {
		return 0, err
	}
	if targetInfo != nil {
		return 0, fmt.Errorf("%w: target %q already exists", ErrConflict, target)
	}
	if err := h.root.Rename(source, target); err != nil {
		return 0, fmt.Errorf("workspace: rename: %w", sanitizeIOError(err))
	}
	return sourceInfo.Size(), nil
}

func (h *host) doCopy(source, target string) (int64, error) {
	if err := validateRel(source); err != nil {
		return 0, err
	}
	if err := validateRel(target); err != nil {
		return 0, err
	}
	if err := h.ensureParent(target); err != nil {
		return 0, err
	}
	sourceInfo, err := h.lstatSafe(source)
	if err != nil {
		return 0, err
	}
	if sourceInfo == nil {
		return 0, fmt.Errorf("%w: source %q", ErrNotFound, source)
	}
	if !safeRegular(sourceInfo) {
		return 0, fmt.Errorf("%w: cp requires a regular source file", ErrPathUnsafe)
	}
	targetInfo, err := h.lstatSafe(target)
	if err != nil {
		return 0, err
	}
	if targetInfo != nil {
		return 0, fmt.Errorf("%w: target %q already exists", ErrConflict, target)
	}
	data, err := h.readFileBytes(source)
	if err != nil {
		return 0, err
	}
	if err := h.writeReplacement(target, data, uint32(sourceInfo.Mode().Perm())); err != nil {
		return 0, err
	}
	return int64(len(data)), nil
}

func (h *host) writeReplacement(rel string, data []byte, mode uint32) error {
	if err := validateRel(rel); err != nil {
		return err
	}
	if err := h.ensureParent(rel); err != nil {
		return err
	}
	tempName, err := id.New("tmp")
	if err != nil {
		return fmt.Errorf("workspace: generate temporary name: %w", sanitizeIOError(err))
	}
	tempRel := tempName
	if index := strings.LastIndexByte(rel, '/'); index >= 0 {
		tempRel = rel[:index+1] + tempName
	}
	if err := validateRel(tempRel); err != nil {
		return err
	}
	perm := os.FileMode(mode) & os.ModePerm
	if perm == 0 {
		perm = os.FileMode(defaultFileMode)
	}
	f, err := h.root.OpenFile(tempRel, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return fmt.Errorf("workspace: create temporary file: %w", sanitizeIOError(err))
	}
	writeErr := writeAll(f, data)
	if writeErr == nil {
		writeErr = f.Sync()
	}
	closeErr := f.Close()
	if writeErr == nil {
		writeErr = closeErr
	}
	if writeErr != nil {
		_ = h.root.Remove(tempRel)
		return fmt.Errorf("workspace: write temporary file: %w", sanitizeIOError(writeErr))
	}
	if err := h.root.Rename(tempRel, rel); err != nil {
		_ = h.root.Remove(tempRel)
		return fmt.Errorf("workspace: rename temporary file: %w", sanitizeIOError(err))
	}
	return nil
}

func (h *host) truncateTo(rel string, size int64) error {
	if size < 0 {
		return fmt.Errorf("%w: negative truncate length", ErrInvalidCommand)
	}
	if err := validateRel(rel); err != nil {
		return err
	}
	f, err := h.root.OpenFile(rel, os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("workspace: open for truncate: %w", sanitizeIOError(err))
	}
	err = f.Truncate(size)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	return sanitizeIOError(err)
}

func validateInverse(inverse Inverse, operationID, atomID string) error {
	if inverse.TargetPath == "" {
		return fmt.Errorf("%w: inverse has no target path", ErrInvalidCommand)
	}
	if err := validateRel(inverse.TargetPath); err != nil {
		return err
	}
	if inverse.SourcePath != "" {
		if err := validateRel(inverse.SourcePath); err != nil {
			return err
		}
	}
	if inverse.Backup != "" {
		if err := validateEvidenceRel(inverse.Backup); err != nil {
			return err
		}
	}
	switch inverse.Kind {
	case inverseRemove, inverseRestore, inverseTruncate, inverseRenameBack, inverseRemoveCopy:
	default:
		return fmt.Errorf("%w: unknown inverse kind %q", ErrInvalidCommand, inverse.Kind)
	}
	if inverse.Kind == inverseRenameBack && inverse.SourcePath == "" {
		return fmt.Errorf("%w: rename inverse has no source path", ErrInvalidCommand)
	}
	if inverse.Kind == inverseTruncate && inverse.PreviousLen < 0 {
		return fmt.Errorf("%w: negative truncate length", ErrInvalidCommand)
	}
	if operationID != "" && atomID != "" && inverse.Backup != "" {
		backup := backupEvidenceRel(operationID, atomID)
		quarantine := quarantineEvidenceRel(operationID, atomID)
		if inverse.Backup != backup && inverse.Backup != quarantine {
			return fmt.Errorf("%w: evidence does not belong to this atom", ErrInvalidCommand)
		}
	}
	return nil
}

func (h *host) verifyAfter(inverse Inverse) error {
	if err := h.ensureOpen(); err != nil {
		return err
	}
	if err := validateInverse(inverse, "", ""); err != nil {
		return err
	}
	state, err := h.fingerprint(inverse.TargetPath)
	if err != nil {
		return err
	}
	if !statesEqual(state, inverse.After) {
		return fmt.Errorf("%w: %q differs from the prepared after state", ErrConflict, inverse.TargetPath)
	}
	if inverse.SourcePath != "" {
		source, err := h.fingerprint(inverse.SourcePath)
		if err != nil {
			return err
		}
		switch inverse.Kind {
		case inverseRenameBack:
			if source.Exists {
				return fmt.Errorf("%w: source %q is occupied after the move", ErrConflict, inverse.SourcePath)
			}
		case inverseRemoveCopy:
			if !statesEqual(source, inverse.After) {
				return fmt.Errorf("%w: source %q changed after the copy", ErrConflict, inverse.SourcePath)
			}
		}
	}
	return nil
}

func (h *host) verifyBefore(inverse Inverse) error {
	if inverse.Kind == inverseRenameBack {
		source, err := h.fingerprint(inverse.SourcePath)
		if err != nil {
			return err
		}
		if !statesEqual(source, inverse.Before) {
			return fmt.Errorf("%w: source %q was not restored", ErrConflict, inverse.SourcePath)
		}
		target, err := h.fingerprint(inverse.TargetPath)
		if err != nil {
			return err
		}
		if target.Exists {
			return fmt.Errorf("%w: target %q still exists after rename back", ErrConflict, inverse.TargetPath)
		}
		return nil
	}
	state, err := h.fingerprint(inverse.TargetPath)
	if err != nil {
		return err
	}
	if !statesEqual(state, inverse.Before) {
		return fmt.Errorf("%w: %q differs from the prepared before state", ErrConflict, inverse.TargetPath)
	}
	return nil
}

func undoErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %w", ErrUnresolved, sanitizeIOError(err))
}

func (h *host) applyInverse(operationID, atomID string, inverse Inverse) error {
	if err := h.ensureOpen(); err != nil {
		return undoErr(err)
	}
	if !validID(operationID) || !validID(atomID) {
		return undoErr(fmt.Errorf("%w: invalid operation or atom ID", ErrInvalidCommand))
	}
	if err := validateInverse(inverse, operationID, atomID); err != nil {
		return undoErr(err)
	}
	if err := h.verifyAfter(inverse); err != nil {
		return undoErr(err)
	}

	var err error
	switch inverse.Kind {
	case inverseRemove:
		err = h.root.Remove(inverse.TargetPath)
	case inverseRestore:
		if inverse.Backup == "" {
			err = fmt.Errorf("%w: restore inverse has no evidence", ErrInvalidCommand)
		} else {
			var data []byte
			data, err = h.readEvidence(inverse.Backup)
			if err == nil {
				mode := inverse.Before.Mode
				if mode == 0 {
					mode = defaultFileMode
				}
				err = h.writeReplacement(inverse.TargetPath, data, mode)
			}
		}
	case inverseTruncate:
		err = h.truncateTo(inverse.TargetPath, inverse.PreviousLen)
	case inverseRenameBack:
		var source PathState
		source, err = h.fingerprint(inverse.SourcePath)
		if err == nil && source.Exists {
			err = fmt.Errorf("%w: source %q is occupied", ErrConflict, inverse.SourcePath)
		}
		if err == nil {
			err = h.root.Rename(inverse.TargetPath, inverse.SourcePath)
		}
	case inverseRemoveCopy:
		err = h.root.Remove(inverse.TargetPath)
	default:
		err = fmt.Errorf("%w: unknown inverse kind %q", ErrInvalidCommand, inverse.Kind)
	}
	if err != nil {
		return undoErr(fmt.Errorf("workspace: apply inverse: %w", sanitizeIOError(err)))
	}
	if err := h.verifyBefore(inverse); err != nil {
		return undoErr(err)
	}
	if inverse.Backup != "" {
		if err := h.consumeEvidence(inverse.Backup); err != nil {
			return undoErr(err)
		}
	}
	return nil
}

func jsonResult(value any) (json.RawMessage, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("workspace: encode result: %w", err)
	}
	return json.RawMessage(data), nil
}
