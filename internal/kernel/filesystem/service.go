package filesystem

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"reassay/internal/kernel/id"
)

type Step struct {
	ID      string          `json:"id"`
	Kind    string          `json:"kind"`
	Stage   int             `json:"stage"`
	Before  PathState       `json:"before"`
	After   PathState       `json:"after"`
	Inverse *Inverse        `json:"inverse,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
}

type Run struct {
	ID      string `json:"id"`
	Source  string `json:"source"`
	Status  string `json:"status"`
	Steps   []Step `json:"steps"`
	Failure string `json:"failure,omitempty"`
}

type Executor struct {
	rootDir string
	dataDir string
}

func New(rootDir, dataDir string) (*Executor, error) {
	h, err := openHost(rootDir, dataDir)
	if err != nil {
		return nil, err
	}
	root := h.rootDir
	data := h.dataDir
	if err := h.close(); err != nil {
		return nil, err
	}
	return &Executor{rootDir: root, dataDir: data}, nil
}

func (e *Executor) Parse(source string) ([]Command, error) {
	return Parse(source)
}

func (e *Executor) Execute(ctx context.Context, source string) (Run, error) {
	if err := ctx.Err(); err != nil {
		return Run{}, err
	}
	commands, err := Parse(source)
	if err != nil {
		return Run{}, err
	}
	h, err := openHost(e.rootDir, e.dataDir)
	if err != nil {
		return Run{}, err
	}
	defer func() { _ = h.close() }()
	opID, err := id.New("op")
	if err != nil {
		return Run{}, err
	}
	op := Run{ID: opID, Source: source, Status: "succeeded", Steps: make([]Step, 0, len(commands))}
	var committed []Step
	for i, cmd := range commands {
		if err := ctx.Err(); err != nil {
			op.Status = "cancelled"
			op.Failure = "the operation was cancelled"
			return op, rollback(h, opID, committed, err)
		}
		atomID, err := id.New("atm")
		if err != nil {
			return op, errors.Join(err, rollback(h, opID, committed, err))
		}
		kind := atomKindFor(cmd.Name)
		before, prepErr := h.fingerprint(beforePathFor(cmd))
		var inverse Inverse
		if prepErr == nil && !isReadKind(kind) {
			inverse, prepErr = h.prepareInverse(opID, atomID, cmd, before)
		}
		if prepErr != nil {
			op.Status = "rolled_back"
			op.Failure = "the command could not be prepared"
			return op, errors.Join(prepErr, rollback(h, opID, committed, prepErr))
		}
		var result json.RawMessage
		var after PathState
		if isReadKind(kind) || extendedAtomKind(cmd.Name) != "" || cmd.Name == "write" || cmd.Name == "append" || cmd.Name == "mkdir" || cmd.Name == "rm" || cmd.Name == "mv" || cmd.Name == "cp" {
			result, after, err = dispatchApply(h, cmd)
		} else {
			err = fmt.Errorf("%w: %q", ErrInvalidCommand, cmd.Name)
		}
		if err != nil {
			op.Status = "rolled_back"
			op.Failure = "the command could not be applied"
			return op, errors.Join(err, rollback(h, opID, committed, err))
		}
		atom := Step{ID: atomID, Kind: kind, Stage: i, Before: before, After: after, Result: result}
		if !isReadKind(kind) {
			inverse.After = after
			atom.Inverse = &inverse
			committed = append(committed, atom)
		}
		op.Steps = append(op.Steps, atom)
	}
	return op, nil
}

func (e *Executor) Undo(op Run) error {
	if len(op.Steps) == 0 {
		return nil
	}
	h, err := openHost(e.rootDir, e.dataDir)
	if err != nil {
		return err
	}
	defer func() { _ = h.close() }()
	var candidates []Step
	for _, atom := range op.Steps {
		if atom.Inverse != nil {
			candidates = append(candidates, atom)
		}
	}
	for i := len(candidates) - 1; i >= 0; i-- {
		atom := candidates[i]
		if err := h.applyInverse(op.ID, atom.ID, *atom.Inverse); err != nil {
			return err
		}
	}
	return nil
}

func dispatchApply(h *host, cmd Command) (json.RawMessage, PathState, error) {
	if extendedAtomKind(cmd.Name) != "" {
		return applyExtended(h, cmd)
	}
	return h.apply(cmd)
}

func rollback(h *host, opID string, atoms []Step, cause error) error {
	var errs []error
	for i := len(atoms) - 1; i >= 0; i-- {
		atom := atoms[i]
		if atom.Inverse == nil {
			continue
		}
		if err := h.applyInverse(opID, atom.ID, *atom.Inverse); err != nil {
			errs = append(errs, err)
		}
	}
	errs = append(errs, cause)
	return errors.Join(errs...)
}

func atomKindFor(name string) string {
	if kind := extendedAtomKind(name); kind != "" {
		return kind
	}
	switch name {
	case "ls":
		return AtomKindListDir
	case "cat":
		return AtomKindReadFile
	case "stat":
		return AtomKindStat
	case "mkdir":
		return AtomKindMkdir
	case "write":
		return AtomKindWriteFile
	case "append":
		return AtomKindAppendFile
	case "rm":
		return AtomKindRemoveFile
	case "mv":
		return AtomKindMoveFile
	case "cp":
		return AtomKindCopyFile
	default:
		return ""
	}
}

func beforePathFor(cmd Command) string {
	if cmd.Name == "mv" {
		return cmd.SourcePath
	}
	return cmd.Path
}

func isReadKind(kind string) bool {
	return kind == AtomKindListDir || kind == AtomKindReadFile || kind == AtomKindStat
}

func Match(pattern, text string) ([]GrepMatch, error) {
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("filesystem: invalid pattern: %w", err)
	}
	matches := make([]GrepMatch, 0)
	for lineNumber, line := range strings.Split(text, "\n") {
		for _, location := range compiled.FindAllStringIndex(line, -1) {
			matches = append(matches, GrepMatch{
				Line:    lineNumber + 1,
				Column:  location[0] + 1,
				Excerpt: boundExcerpt(line, location[0], location[1]),
			})
		}
	}
	return matches, nil
}

func SafeSearch(pattern, text string) ([]GrepMatch, error) {
	return Match(pattern, text)
}

type GrepMatch struct {
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
	Excerpt string `json:"excerpt"`
}

func Grep(root, pattern string, limit int) ([]GrepMatch, error) {
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("filesystem: invalid pattern: %w", err)
	}
	if limit <= 0 {
		limit = 100
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	canonical, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return nil, err
	}
	matches := make([]GrepMatch, 0, limit)
	err = filepath.WalkDir(canonical, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || len(matches) >= limit {
			return walkErr
		}
		if entry.IsDir() {
			if entry.Name() == ".git" || entry.Name() == ".reassay" {
				return filepath.SkipDir
			}
			return nil
		}
		info, infoErr := entry.Info()
		if infoErr != nil || !info.Mode().IsRegular() || !accessSafe(path) {
			return nil
		}
		if info.Size() > maxFileBytes {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil
		}
		rel, relErr := filepath.Rel(canonical, path)
		if relErr != nil {
			return nil
		}
		for lineNumber, line := range strings.Split(string(data), "\n") {
			locations := compiled.FindAllStringIndex(line, -1)
			for _, location := range locations {
				matches = append(matches, GrepMatch{
					Path:    filepath.ToSlash(rel),
					Line:    lineNumber + 1,
					Column:  location[0] + 1,
					Excerpt: boundExcerpt(line, location[0], location[1]),
				})
				if len(matches) >= limit {
					return filepath.SkipAll
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return matches, nil
}

func boundExcerpt(line string, start, end int) string {
	low := start - 40
	if low < 0 {
		low = 0
	}
	for low > 0 && !utf8.RuneStart(line[low]) {
		low--
	}
	high := end + 40
	if high > len(line) {
		high = len(line)
	}
	for high > low && high < len(line) && !utf8.RuneStart(line[high]) {
		high--
	}
	return line[low:high]
}

type Symbol struct {
	Name string   `json:"name"`
	Kind string   `json:"kind"`
	Path string   `json:"path"`
	Line int      `json:"line"`
}

type Xref struct {
	Symbol string `json:"symbol"`
	Path   string `json:"path"`
	Line   int    `json:"line"`
	Kind   string `json:"kind"`
}

type Analysis struct {
	HardLinks [][]string         `json:"hard_links"`
	Symbols   []Symbol           `json:"symbols"`
	Callers   map[string][]string `json:"callers"`
	Callees   map[string][]string `json:"callees"`
	Xrefs     []Xref             `json:"xrefs"`
}

func Analyze(root string) (Analysis, error) {
	out := Analysis{
		HardLinks: make([][]string, 0),
		Symbols:   make([]Symbol, 0),
		Callers:   make(map[string][]string),
		Callees:   make(map[string][]string),
		Xrefs:     make([]Xref, 0),
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return out, err
	}
	canonical, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return out, err
	}
	declarations := regexp.MustCompile(`\b(func|class|struct|interface|type|def|const|var)\s+([A-Za-z_][A-Za-z0-9_]*)`)
	calls := regexp.MustCompile(`\b([A-Za-z_][A-Za-z0-9_]*)\s*\(`)
	type fileRef struct {
		name string
		info os.FileInfo
	}
	var refs []fileRef
	err = filepath.WalkDir(canonical, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if entry.Name() == ".git" || entry.Name() == ".reassay" {
				return filepath.SkipDir
			}
			return nil
		}
		if !accessSafe(path) {
			return nil
		}
		info, infoErr := entry.Info()
		if infoErr != nil || !info.Mode().IsRegular() || info.Size() > maxFileBytes {
			return nil
		}
		rel, relErr := filepath.Rel(canonical, path)
		if relErr != nil {
			return relErr
		}
		name := filepath.ToSlash(rel)
		refs = append(refs, fileRef{name: name, info: info})
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil
		}
		for lineNumber, line := range strings.Split(string(data), "\n") {
			for _, match := range declarations.FindAllStringSubmatch(line, -1) {
				symbol := Symbol{Name: match[2], Kind: match[1], Path: name, Line: lineNumber + 1}
				out.Symbols = append(out.Symbols, symbol)
				out.Xrefs = append(out.Xrefs, Xref{Symbol: symbol.Name, Path: name, Line: symbol.Line, Kind: "definition"})
			}
			for _, match := range calls.FindAllStringSubmatch(line, -1) {
				caller := match[1]
				out.Callees[caller] = appendUnique(out.Callees[caller], name)
				out.Callers[name] = appendUnique(out.Callers[name], caller)
				out.Xrefs = append(out.Xrefs, Xref{Symbol: caller, Path: name, Line: lineNumber + 1, Kind: "call"})
			}
		}
		return nil
	})
	if err != nil {
		return out, err
	}
	for i := 0; i < len(refs); i++ {
		for j := i + 1; j < len(refs); j++ {
			if !os.SameFile(refs[i].info, refs[j].info) {
				continue
			}
			found := false
			for k, group := range out.HardLinks {
				if containsString(group, refs[i].name) {
					out.HardLinks[k] = appendUnique(group, refs[j].name)
					found = true
				} else if containsString(group, refs[j].name) {
					out.HardLinks[k] = appendUnique(group, refs[i].name)
					found = true
				}
			}
			if !found {
				out.HardLinks = append(out.HardLinks, []string{refs[i].name, refs[j].name})
			}
		}
	}
	sort.Slice(out.Symbols, func(i, j int) bool {
		if out.Symbols[i].Path != out.Symbols[j].Path {
			return out.Symbols[i].Path < out.Symbols[j].Path
		}
		return out.Symbols[i].Line < out.Symbols[j].Line
	})
	return out, nil
}

func containsString(values []string, value string) bool {
	for _, existing := range values {
		if existing == value {
			return true
		}
	}
	return false
}

func appendUnique(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func accessSafe(path string) bool {
	for _, component := range strings.Split(filepath.ToSlash(path), "/") {
		lower := strings.ToLower(component)
		if lower == ".git" || lower == ".reassay" {
			return false
		}
	}
	return true
}
