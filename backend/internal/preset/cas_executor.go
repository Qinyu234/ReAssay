package preset

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/reassay/reassay/internal/cas"
	"github.com/reassay/reassay/internal/fsops"
	historypkg "github.com/reassay/reassay/internal/history"
	"github.com/reassay/reassay/internal/securepath"
	"github.com/reassay/reassay/internal/store"
)

type CASExecutor struct {
	Engine          store.Engine
	Blobs           *cas.BlobStore
	SessionID       string
	WPID            string
	BranchID        string
	SnapshotID      string
	GrantID         string
	Grant           store.GrantRow
	WaitState       string
	TurnActive      bool
	TurnValid       bool
	Tainted         bool
	PrincipalID     string
	InvocationID    string
	WriterPrincipal string
}

type workspaceRoot struct {
	mount   string
	host    string
	live    bool
	private bool
}

type snapshotState struct {
	snapID string
	files  map[string]cas.Entry
	dirs   map[string]bool
	loader *store.CASLoader
}

func (e *CASExecutor) Execute(ctx context.Context, lowered Lowering) (Result, error) {
	if e == nil || e.Engine == nil || e.Blobs == nil {
		return Result{}, ErrCASFirst
	}
	if e.SessionID == "" || e.WPID == "" || e.BranchID == "" || e.GrantID == "" {
		return Result{}, ErrUnauthorizedScope
	}
	if e.WaitState != "Ready" {
		return Result{}, ErrSessionNotReady
	}
	if !e.TurnActive || !e.TurnValid {
		return Result{}, ErrTurnRevoked
	}
	roots, err := store.LoadWorkspaceRoots(ctx, e.Engine, e.WPID)
	if err != nil {
		return Result{}, err
	}
	state, err := e.loadSnapshot(ctx)
	if err != nil {
		return Result{}, err
	}

	switch lowered.Name {
	case ToolRead:
		return e.executeRead(ctx, lowered, state, roots)
	case ToolGrep:
		return e.executeGrep(ctx, lowered, state, roots)
	case ToolGlob:
		return e.executeGlob(ctx, lowered, state, roots)
	case ToolCommand:
		return e.executeCommand(ctx, lowered, state, roots)
	case ToolEdit, ToolWrite:
		return e.executeWrite(ctx, lowered, state, roots)
	}
	return Result{}, fmt.Errorf("%w: unknown preset %s", ErrInvalidCall, lowered.Name)
}

func (e *CASExecutor) executeRead(ctx context.Context, lowered Lowering, state snapshotState, roots []store.WorkspaceRootRow) (Result, error) {
	rel, root, err := e.resolve(lowered.Args["path"].(string), roots)
	if err != nil {
		return Result{}, err
	}
	if err := e.authorize(lowered, rel, root.mount, false); err != nil {
		return Result{}, err
	}
	entry, ok := state.files[rel]
	if !ok {
		return Result{}, fmt.Errorf("path not found: %s", rel)
	}
	content, err := e.Blobs.Get(cas.Hash(entry.Hash))
	if err != nil {
		return Result{}, err
	}
	if err := e.markPrivateRead(ctx, root.private); err != nil {
		return Result{}, err
	}
	start, _ := lowered.Args["start_line"].(int)
	end, _ := lowered.Args["end_line"].(int)
	window, err := fsops.SedRContent(content, start, end)
	if err != nil {
		return Result{}, err
	}
	return Result{Output: map[string]any{"path": rel, "lines": window.Lines, "total_lines": window.TotalLines, "snap_id": state.snapID}}, nil
}

func (e *CASExecutor) executeGrep(ctx context.Context, lowered Lowering, state snapshotState, roots []store.WorkspaceRootRow) (Result, error) {
	pattern, _ := lowered.Args["pattern"].(string)
	literal, _ := lowered.Args["literal"].(bool)
	prefix, _ := lowered.Args["path_prefix"].(string)
	relPrefix, root, err := e.resolvePrefix(prefix, roots)
	if err != nil {
		return Result{}, err
	}
	if err := e.authorize(lowered, relPrefix, root.mount, false); err != nil {
		return Result{}, err
	}
	re, err := fsops.CompileGrepPattern(fsops.GrepArgs{Pattern: pattern, Literal: literal})
	if err != nil {
		return Result{}, err
	}
	if err := e.markPrivateRead(ctx, root.private); err != nil {
		return Result{}, err
	}
	matches := grepSnapshot(state, re, relPrefix)
	return Result{Output: map[string]any{"matches": matches, "snap_id": state.snapID}}, nil
}

func (e *CASExecutor) executeGlob(ctx context.Context, lowered Lowering, state snapshotState, roots []store.WorkspaceRootRow) (Result, error) {
	dir, _ := lowered.Args["dir_path"].(string)
	relDir, root, err := e.resolveDir(dir, roots)
	if err != nil {
		return Result{}, err
	}
	if err := e.authorize(lowered, relDir, root.mount, false); err != nil {
		return Result{}, err
	}
	pattern, _ := lowered.Args["pattern"].(string)
	maxDepth, _ := lowered.Args["max_depth"].(int)
	if maxDepth <= 0 {
		maxDepth = maxDepthUnbounded
	}
	if err := e.markPrivateRead(ctx, root.private); err != nil {
		return Result{}, err
	}
	items := globSnapshot(state, relDir, pattern, maxDepth)
	return Result{Output: map[string]any{"items": items, "snap_id": state.snapID}}, nil
}

func (e *CASExecutor) executeCommand(ctx context.Context, lowered Lowering, state snapshotState, roots []store.WorkspaceRootRow) (Result, error) {
	commands, err := LowerCommand(lowered.Command)
	if err != nil {
		return Result{}, err
	}

	var outputs []any
	for _, command := range commands {
		dir := "."
		if len(command.Args) == 1 {
			dir = command.Args[0]
		} else if len(command.Args) > 1 {
			return Result{}, fmt.Errorf("fs_ls accepts at most one directory")
		}
		relDir, root, err := e.resolveDir(dir, roots)
		if err != nil {
			return Result{}, err
		}
		if err := e.authorize(lowered, relDir, root.mount, false); err != nil {
			return Result{}, err
		}
		if err := e.markPrivateRead(ctx, root.private); err != nil {
			return Result{}, err
		}
		outputs = append(outputs, map[string]any{"name": command.Name, "items": listDir(state, relDir)})
	}
	return Result{Output: map[string]any{"commands": outputs, "snap_id": state.snapID}}, nil
}

func (e *CASExecutor) executeWrite(ctx context.Context, lowered Lowering, state snapshotState, roots []store.WorkspaceRootRow) (Result, error) {
	if err := e.checkWriteNoWriteDown(roots); err != nil {
		return Result{}, err
	}
	var rel string
	var root workspaceRoot
	var err error
	switch lowered.Name {
	case ToolEdit:
		rel, root, err = e.resolve(lowered.Args["path"].(string), roots)
	case ToolWrite:
		rel, root, err = e.resolveNewPath(lowered.Args["path"].(string), roots)
	}
	if err != nil {
		return Result{}, err
	}
	if err := e.authorize(lowered, rel, root.mount, true); err != nil {
		return Result{}, err
	}
	if !root.live {
		return Result{}, fmt.Errorf("mutation requires a live mount")
	}

	files := copyFiles(state.files)
	dirs := copyDirs(state.dirs)
	oldContent := []byte(nil)
	oldEntry, existed := files[rel]
	if existed {
		oldContent, err = e.Blobs.Get(cas.Hash(oldEntry.Hash))
		if err != nil {
			return Result{}, err
		}
	}
	if err := e.markPrivateRead(ctx, root.private); err != nil {
		return Result{}, err
	}
	var newContent []byte
	op := historypkg.OpCreate
	if lowered.Name == ToolEdit {
		oldString, _ := lowered.Args["old_string"].(string)
		newString, _ := lowered.Args["new_string"].(string)
		expected, _ := lowered.Args["expected_replacements"].(int)
		actual := strings.Count(string(oldContent), oldString)
		if actual != expected || !existed {
			return Result{}, fmt.Errorf("%w: expected %d replacements, found %d", ErrEditAnchorMismatch, expected, actual)
		}
		if oldString == newString {
			return Result{Output: map[string]any{"path": rel, "changed": false, "snap_id": state.snapID}}, nil
		}
		newContent = []byte(strings.Replace(string(oldContent), oldString, newString, expected))
		op = historypkg.OpModify
	} else {
		newContent = []byte(lowered.Args["content"].(string))
		if existed {
			op = historypkg.OpModify
		}
		if string(oldContent) == string(newContent) && existed {
			return Result{Output: map[string]any{"path": rel, "changed": false, "snap_id": state.snapID}}, nil
		}
	}

	blob, err := e.Blobs.Put(newContent)
	if err != nil {
		return Result{}, fmt.Errorf("%w: %w", ErrCASFirst, err)
	}
	hash := historypkg.Hash(blob)
	base := path.Base(rel)
	dir := path.Dir(rel)
	if dir == "." {
		dir = ""
	}
	name := base
	files[rel] = cas.Entry{Name: name, Kind: cas.KindFile, Exec: oldEntry.Exec, Hash: cas.Hash(hash)}
	dirs[dir] = true
	addParentDirs(dirs, dir)
	newRoot, err := e.putTree(ctx, files, dirs)
	if err != nil {
		return Result{}, fmt.Errorf("%w: %w", ErrCASFirst, err)
	}
	invocation := e.InvocationID
	if invocation == "" {
		invocation = "preset_" + lowered.Name
	}
	writer := e.WriterPrincipal
	if writer == "" {
		writer = "agent"
	}
	newSnapID := historypkg.DerivedSnapID("preset", state.snapID, string(op)+"\x00"+rel+"\x00"+cas.Hash(newRoot).String()+"\x00"+invocation)
	compensation := historypkg.CompensationOp{Op: historypkg.CompRebindPath, Path: rel, Kind: "file"}
	if existed {
		compensation.BlobHash = oldEntry.Hash.String()
	}
	compensations := []historypkg.CompensationOp{compensation, {Op: historypkg.CompSetBranchHead, BranchID: e.BranchID, SnapID: state.snapID}}
	readDir := dir
	if readDir == "" {
		readDir = "."
	}
	reads := []historypkg.Predicate{{Kind: historypkg.PredContentRead, Path: rel}, {Kind: historypkg.PredDirListing, Path: readDir}}
	writes := []historypkg.WriteOp{{Path: rel, Op: op}}
	tx, err := e.Engine.BeginTx(ctx)
	if err != nil {
		return Result{}, err
	}
	now := time.Now().UnixMilli()
	var counter int64
	_ = tx.QueryRow(ctx, `SELECT COALESCE(MAX(hlc_counter), 0) FROM tx_log WHERE hlc_wall_ms = ?`, now).Scan(&counter)
	_, err = store.CommitTxLog(ctx, tx, store.TxCommit{WpID: e.WPID, BranchID: e.BranchID, BaseSnapID: state.snapID, NewSnapID: newSnapID, WriterPrincipal: writer, HlcWallMs: now, HlcCounter: counter + 1, InvocationIDs: []string{invocation}, ReadSet: reads, WriteSet: writes, RootTreeSHA256: newRoot[:], CompensationOps: compensations, IsReversible: 1})
	if err != nil {
		_ = tx.Rollback()
		return Result{}, err
	}
	if err := tx.Commit(); err != nil {
		_ = tx.Rollback()
		return Result{}, err
	}

	if root.live && root.host != "" {

		if err := atomicHostWrite(root.host, rel, newContent, oldEntry.Exec); err != nil {
			return Result{}, fmt.Errorf("committed CAS; live materialization pending: %w", err)
		}
	}
	return Result{Output: map[string]any{"path": rel, "changed": true, "snap_id": newSnapID, "blob_sha256": blob.String(), "root_tree_sha256": cas.Hash(newRoot).String()}}, nil
}

func (e *CASExecutor) loadSnapshot(ctx context.Context) (snapshotState, error) {
	snapID := e.SnapshotID
	if snapID == "" {

		var err error
		snapID, err = e.currentHead(ctx)
		if err != nil {
			return snapshotState{}, fmt.Errorf("%w: current head: %w", ErrCASFirst, err)
		}
		if snapID == "" {
			return snapshotState{}, ErrCASFirst
		}
	} else {

		ok, err := snapshotReachableOnBranch(ctx, e.Engine, e.WPID, e.BranchID, snapID)
		if err != nil {
			return snapshotState{}, fmt.Errorf("%w: reachability: %w", ErrCASFirst, err)
		}
		if !ok {
			return snapshotState{}, ErrUnauthorizedScope
		}
	}
	row, err := store.LoadSnapshot(ctx, e.Engine, e.WPID, snapID)
	if err != nil {

		if snapID == e.SnapshotID {
			return snapshotState{}, fmt.Errorf("%w: %w", ErrUnauthorizedScope, err)
		}
		return snapshotState{}, fmt.Errorf("%w: %w", ErrCASFirst, err)
	}
	if row.WpID != e.WPID {
		return snapshotState{}, ErrUnauthorizedScope
	}
	loader := &store.CASLoader{Q: e.Engine, Blobs: e.Blobs}
	files, dirs, err := readTree(loader, row.RootTree, "")
	if err != nil {
		return snapshotState{}, err
	}
	return snapshotState{snapID: row.SnapID, files: files, dirs: dirs, loader: loader}, nil
}

func snapshotReachableOnBranch(ctx context.Context, q store.Querier, wpID, branchID, snapID string) (bool, error) {
	if wpID == "" || branchID == "" || snapID == "" {
		return false, nil
	}
	snap, err := store.LoadSnapshot(ctx, q, wpID, snapID)
	if err != nil {

		return false, err
	}
	if snap.WpID != wpID {
		return false, nil
	}

	var head, fork string
	err = q.QueryRow(ctx,
		`SELECT head_snap_id, COALESCE(fork_snap_id, '') FROM branches WHERE wp_id = ? AND branch_id = ?`,
		wpID, branchID,
	).Scan(&head, &fork)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	if head == "" {
		return false, nil
	}
	reachable := map[string]bool{}
	seeds := map[string]bool{}
	if head != "" {
		seeds[head] = true
	}
	if fork != "" {
		seeds[fork] = true
	}

	history, err := store.LoadTxLogRows(ctx, q, store.TxLogFilter{WpID: wpID, BranchID: branchID})
	if err != nil {
		return false, err
	}
	for _, r := range history {
		if r.NewSnapID != "" {
			seeds[r.NewSnapID] = true
		}
		if r.BaseSnapID != "" {
			seeds[r.BaseSnapID] = true
		}
	}

	visited := map[string]bool{}
	var addAncestors func(id string)
	addAncestors = func(id string) {
		if id == "" || visited[id] {
			return
		}
		visited[id] = true
		reachable[id] = true
		s, err := store.LoadSnapshot(ctx, q, wpID, id)
		if err != nil {
			return
		}
		if s.WpID != wpID {
			return
		}
		addAncestors(s.ParentSnapID)
	}
	for seed := range seeds {
		addAncestors(seed)
	}
	return reachable[snapID], nil
}

func (e *CASExecutor) currentHead(ctx context.Context) (string, error) {
	var snap string
	if err := e.Engine.QueryRow(ctx, `SELECT head_snap_id FROM branches WHERE wp_id = ? AND branch_id = ?`, e.WPID, e.BranchID).Scan(&snap); err != nil {
		return "", err
	}
	return snap, nil
}

func readTree(loader *store.CASLoader, root historypkg.Hash, prefix string) (map[string]cas.Entry, map[string]bool, error) {
	entries, err := loader.LoadTree(root)
	if err != nil {
		return nil, nil, err
	}
	files := map[string]cas.Entry{}
	dirs := map[string]bool{prefix: true}
	for _, entry := range entries {
		name := entry.Name
		if prefix != "" {
			name = prefix + "/" + name
		}
		switch entry.Kind {
		case historypkg.KindFile:
			files[name] = cas.Entry{Name: entry.Name, Kind: cas.KindFile, Exec: entry.Exec, Hash: cas.Hash(entry.Hash)}
		case historypkg.KindDir:
			dirs[name] = true
			nestedFiles, nestedDirs, err := readTree(loader, entry.Hash, name)
			if err != nil {
				return nil, nil, err
			}
			for key, value := range nestedFiles {
				files[key] = value
			}
			for key, value := range nestedDirs {
				dirs[key] = value
			}
		}
	}
	return files, dirs, nil
}

func (e *CASExecutor) putTree(ctx context.Context, files map[string]cas.Entry, dirs map[string]bool) (historypkg.Hash, error) {
	byDir := map[string]map[string]cas.Entry{}
	for _, dir := range mapKeys(dirs) {
		byDir[dir] = map[string]cas.Entry{}
	}
	for name, entry := range files {
		dir := path.Dir(name)
		if dir == "." {
			dir = ""
		}
		if byDir[dir] == nil {
			byDir[dir] = map[string]cas.Entry{}
		}
		copy := entry
		copy.Name = path.Base(name)
		byDir[dir][copy.Name] = copy
	}

	for name := range byDir {
		dirs[name] = true
	}
	for _, dir := range sortedDirs(dirs) {
		if dir == "" {
			continue
		}
		child, err := buildTree(byDir[dir])
		if err != nil {
			return historypkg.Hash{}, err
		}
		childHash := child.Hash()
		raw, err := child.EntriesJSON()
		if err != nil {
			return historypkg.Hash{}, err
		}
		if err := e.insertTree(ctx, childHash, raw); err != nil {
			return historypkg.Hash{}, err
		}
		parent := path.Dir(dir)
		if parent == "." {
			parent = ""
		}
		if byDir[parent] == nil {
			byDir[parent] = map[string]cas.Entry{}
		}
		name := path.Base(dir)
		byDir[parent][name] = cas.Entry{Name: name, Kind: cas.KindDir, Hash: childHash}
	}
	root, err := buildTree(byDir[""])
	if err != nil {
		return historypkg.Hash{}, err
	}
	raw, err := root.EntriesJSON()
	if err != nil {
		return historypkg.Hash{}, err
	}
	if err := e.insertTree(ctx, root.Hash(), raw); err != nil {
		return historypkg.Hash{}, err
	}
	return historypkg.Hash(root.Hash()), nil
}

func (e *CASExecutor) insertTree(ctx context.Context, hash cas.Hash, raw []byte) error {

	_, err := e.Engine.Exec(ctx, `INSERT OR IGNORE INTO file_trees (tree_sha256, entries_json) VALUES (?, ?)`, hash[:], string(raw))
	return err
}

func buildTree(entries map[string]cas.Entry) (cas.Tree, error) {
	list := make([]cas.Entry, 0, len(entries))
	for _, entry := range entries {
		list = append(list, entry)
	}
	return cas.NewTree(list...), nil
}

func (e *CASExecutor) resolve(input string, roots []store.WorkspaceRootRow) (string, workspaceRoot, error) {
	return e.resolvePath(input, roots)
}
func (e *CASExecutor) resolveNewPath(input string, roots []store.WorkspaceRootRow) (string, workspaceRoot, error) {
	return e.resolvePath(input, roots)
}
func (e *CASExecutor) resolvePath(input string, roots []store.WorkspaceRootRow) (string, workspaceRoot, error) {
	clean, err := cleanWorkspacePath(input)
	if err != nil {
		return "", workspaceRoot{}, err
	}
	root, rel, err := selectMount(clean, roots)
	if err != nil {
		return "", workspaceRoot{}, err
	}

	if rel != "" {
		if err := securepath.ValidateRelative(rel); err != nil {
			return "", workspaceRoot{}, fmt.Errorf("%w: %w", ErrUnauthorizedScope, err)
		}
	}
	return rel, root, nil
}

func (e *CASExecutor) resolveDir(input string, roots []store.WorkspaceRootRow) (string, workspaceRoot, error) {
	if strings.TrimSpace(input) == "" || input == "." {
		return e.resolveDirForMount("", roots)
	}
	clean, err := cleanWorkspacePath(input)
	if err != nil {
		return "", workspaceRoot{}, err
	}
	root, rel, err := selectMount(clean, roots)
	if err != nil {
		return "", workspaceRoot{}, err
	}
	return rel, root, nil
}

func (e *CASExecutor) resolveDirForMount(rel string, roots []store.WorkspaceRootRow) (string, workspaceRoot, error) {
	if len(roots) == 0 {
		return "", workspaceRoot{}, ErrUnauthorizedScope
	}
	rootsCopy := append([]store.WorkspaceRootRow(nil), roots...)
	sort.Slice(rootsCopy, func(i, j int) bool { return rootsCopy[i].MountPath < rootsCopy[j].MountPath })

	return rel, mountOf(rootsCopy[0]), nil
}

func (e *CASExecutor) resolvePrefix(input string, roots []store.WorkspaceRootRow) (string, workspaceRoot, error) {
	if strings.TrimSpace(input) == "" {
		return e.resolveDirForMount("", roots)
	}
	clean, err := cleanWorkspacePath(input)
	if err != nil {
		return "", workspaceRoot{}, err
	}
	root, rel, err := selectMount(clean, roots)
	if err != nil {
		return "", workspaceRoot{}, err
	}
	return rel, root, nil
}

func cleanWorkspacePath(input string) (string, error) {
	if strings.TrimSpace(input) == "" || input == "." {
		return "", nil
	}
	if strings.Contains(input, "\x00") || strings.HasPrefix(input, "/") || strings.HasPrefix(input, `\`) {
		return "", ErrUnauthorizedScope
	}
	normalized := strings.ReplaceAll(input, `\`, "/")
	if len(normalized) >= 2 && normalized[1] == ':' {
		return "", ErrUnauthorizedScope
	}
	for _, segment := range strings.Split(normalized, "/") {
		if segment == ".." {
			return "", ErrUnauthorizedScope
		}
	}
	cleaned := path.Clean(normalized)
	if cleaned == "." {
		return "", nil
	}
	if strings.HasPrefix(cleaned, "../") || cleaned == ".." {
		return "", ErrUnauthorizedScope
	}
	if err := securepath.ValidateRelative(cleaned); err != nil {
		return "", fmt.Errorf("%w: %w", ErrUnauthorizedScope, err)
	}
	return cleaned, nil
}

func selectMount(cleaned string, roots []store.WorkspaceRootRow) (workspaceRoot, string, error) {
	if len(roots) == 0 {
		return workspaceRoot{}, "", ErrUnauthorizedScope
	}
	sorted := append([]store.WorkspaceRootRow(nil), roots...)
	sort.Slice(sorted, func(i, j int) bool { return len(sorted[i].MountPath) > len(sorted[j].MountPath) })
	for _, row := range sorted {
		mount := strings.Trim(row.MountPath, "/")
		if mount == "" || cleaned == mount || strings.HasPrefix(cleaned, mount+"/") {
			rel := strings.TrimPrefix(cleaned, mount)
			rel = strings.TrimPrefix(rel, "/")
			return mountOf(row), rel, nil
		}
	}

	if len(sorted) == 1 {
		return mountOf(sorted[0]), cleaned, nil
	}

	for _, row := range sorted {
		if strings.Trim(row.MountPath, "/") == "" {
			return mountOf(row), cleaned, nil
		}
	}
	return workspaceRoot{}, "", ErrUnauthorizedScope
}

func mountOf(row store.WorkspaceRootRow) workspaceRoot {
	return workspaceRoot{mount: strings.Trim(row.MountPath, "/"), host: row.HostPath, live: row.Live, private: row.IsPrivate != 0}
}

func (e *CASExecutor) authorize(lowered Lowering, rel, mount string, write bool) error {
	allowedOps, err := store.JSONStringSlice(e.Grant.AllowedOpsJSON)
	if err != nil {
		return ErrUnauthorizedScope
	}
	canonical := canonicalToolOps(lowered.Name)
	if !containsOp(allowedOps, "*") {
		ok := false
		for _, op := range canonical {
			if containsOp(allowedOps, op) {
				ok = true
				break
			}
		}
		if !ok {
			return fmt.Errorf("%w: operation %s", ErrUnauthorizedScope, lowered.Name)
		}
	}
	var scopes map[string]struct {
		Mode         string   `json:"mode"`
		PathPrefixes []string `json:"path_prefixes"`
	}
	if err := json.Unmarshal([]byte(e.Grant.WpScopesJSON), &scopes); err != nil {
		return ErrUnauthorizedScope
	}
	scope, ok := scopes[e.WPID]
	if !ok || scope.Mode == "" || scope.Mode == "NONE" {
		return ErrUnauthorizedScope
	}
	if write && scope.Mode != "RW" {
		return ErrUnauthorizedScope
	}
	if !write && scope.Mode != "RO" && scope.Mode != "RW" {
		return ErrUnauthorizedScope
	}
	canonicalPath := mount
	if rel != "" {
		if canonicalPath != "" {
			canonicalPath += "/"
		}
		canonicalPath += rel
	}
	if len(scope.PathPrefixes) != 0 {
		ok := false
		for _, prefix := range scope.PathPrefixes {
			prefix = strings.Trim(strings.TrimSpace(prefix), "/")
			if prefix == "" || canonicalPath == prefix || strings.HasPrefix(canonicalPath, prefix+"/") || (mount != "" && mount == prefix) {
				ok = true
				break
			}
		}
		if !ok {
			return ErrUnauthorizedScope
		}
	}

	if e.GrantID != e.Grant.GrantID {
		return ErrUnauthorizedScope
	}
	return nil
}

func canonicalToolOps(name string) []string {
	switch name {
	case ToolRead:
		return []string{"fs_sed_r", "fs_cat", "ContentRead"}
	case ToolGrep:
		return []string{"fs_grep", "ContentRead", "GlobMatch"}
	case ToolGlob:
		return []string{"fs_ls", "fs_find", "DirListing", "GlobMatch"}
	case ToolCommand:
		return []string{"fs_ls", "DirListing"}
	case ToolEdit:
		return []string{"fs_sed", "fs_tee"}
	case ToolWrite:
		return []string{"fs_tee"}
	}
	return nil
}

func (e *CASExecutor) checkWriteNoWriteDown(roots []store.WorkspaceRootRow) error {
	if !e.Tainted {
		return nil
	}
	for _, root := range roots {
		if root.IsPrivate == 0 && root.Live && root.HostPath != "" {
			return ErrUnauthorizedScope
		}
	}
	return nil
}

func (e *CASExecutor) markPrivateRead(ctx context.Context, private bool) error {
	if !private && !e.Tainted {
		return nil
	}
	_, err := e.Engine.Exec(ctx, `
WITH RECURSIVE tree(session_id) AS (
  SELECT session_id FROM sessions WHERE session_id = ?
  UNION SELECT s.session_id FROM sessions s JOIN tree t ON s.parent_session_id = t.session_id
)
UPDATE sessions SET tainted_private = 1 WHERE session_id IN (SELECT session_id FROM tree)`, e.SessionID)
	if err != nil {
		return err
	}
	_, err = e.Engine.Exec(ctx, `UPDATE context_streams SET tainted_private = 1 WHERE context_id IN (SELECT active_context_id FROM sessions WHERE session_id IN (SELECT session_id FROM (WITH RECURSIVE tree(session_id) AS (SELECT session_id FROM sessions WHERE session_id = ? UNION SELECT s.session_id FROM sessions s JOIN tree t ON s.parent_session_id = t.session_id) SELECT session_id FROM tree)))`, e.SessionID)
	return err
}

func grepSnapshot(state snapshotState, re *regexp.Regexp, prefix string) []map[string]any {
	paths := sortedFilePaths(state.files)
	fold := func(s string) string { return s }
	if runtime.GOOS == "windows" {
		fold = strings.ToLower
	}
	ignore := fsops.NewTreeMatcher(fsops.IgnoreOptions{Fold: fold, Loader: snapshotIgnoreLoader{files: state.files, blobs: state.loader.Blobs}})

	for _, dir := range mapKeys(state.dirs) {
		if err := ignore.LoadDir(dir); err != nil {
			continue
		}
	}
	var matches []map[string]any
	for _, name := range paths {
		if prefix != "" && name != prefix && !strings.HasPrefix(name, prefix+"/") {
			continue
		}
		if path.Base(name) == ".gitignore" {
			continue
		}
		if ignore.Match(name, false) {
			continue
		}
		data, err := state.loader.ReadBlob(state.files[name].Hash)
		if err != nil {
			continue
		}
		lines := strings.Split(string(data), "\n")
		for index, line := range lines {
			if re.MatchString(line) {
				matches = append(matches, map[string]any{"path": name, "line": index + 1, "text": line})
			}
		}
	}
	if matches == nil {
		matches = []map[string]any{}
	}
	return matches
}

type snapshotIgnoreLoader struct {
	files map[string]cas.Entry
	blobs *cas.BlobStore
}

func (l snapshotIgnoreLoader) IgnoreLines(dir string) ([]string, error) {
	name := ".gitignore"
	if dir != "" && dir != "." {
		name = strings.Trim(dir, "/") + "/.gitignore"
	}
	entry, ok := l.files[name]
	if !ok || l.blobs == nil {
		return nil, nil
	}
	data, err := l.blobs.Get(entry.Hash)
	if err != nil {
		return nil, nil
	}
	raw := strings.Split(strings.TrimPrefix(string(data), "\uFEFF"), "\n")
	out := make([]string, 0, len(raw))
	for _, line := range raw {
		out = append(out, strings.TrimSuffix(line, "\r"))
	}
	if len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out, nil
}

func globSnapshot(state snapshotState, dir, pattern string, maxDepth int) []map[string]any {
	if pattern == "" {
		return listDir(state, dir)
	}
	dir = strings.Trim(dir, "/")
	prefix := ""
	if dir != "" {
		prefix = dir + "/"
	}

	withinDepth := func(rel string) bool {
		if maxDepth <= 0 {
			return true
		}
		return strings.Count(rel, "/")+1 <= maxDepth
	}
	matchesPattern := func(rel string) bool {
		if strings.Contains(pattern, "/") {
			ok, _ := path.Match(pattern, rel)
			return ok
		}
		ok, _ := path.Match(pattern, path.Base(rel))
		return ok
	}
	seen := map[string]bool{}
	var filtered []map[string]any
	add := func(rel, kind string, exec bool) {
		if rel == "" || seen[rel] || !withinDepth(rel) || !matchesPattern(rel) {
			return
		}
		seen[rel] = true
		item := map[string]any{"name": rel, "kind": kind}
		if kind == "file" {
			item["exec"] = exec
		}
		filtered = append(filtered, item)
	}
	for name, entry := range state.files {
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		add(strings.TrimPrefix(name, prefix), "file", entry.Exec)
	}
	for name := range state.dirs {
		if name == dir || name == "" || !strings.HasPrefix(name, prefix) {
			continue
		}
		add(strings.TrimPrefix(name, prefix), "dir", false)
	}
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i]["name"].(string) < filtered[j]["name"].(string)
	})
	if filtered == nil {
		filtered = []map[string]any{}
	}
	return filtered
}

func listDir(state snapshotState, dir string) []map[string]any {
	dir = strings.Trim(dir, "/")
	prefix := ""
	if dir != "" {
		prefix = dir + "/"
	}
	seen := map[string]bool{}
	var items []map[string]any
	for name, entry := range state.files {
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		rest := strings.TrimPrefix(name, prefix)
		if rest == "" || strings.Contains(rest, "/") {
			continue
		}
		seen[rest] = true
		items = append(items, map[string]any{"name": rest, "kind": "file", "exec": entry.Exec})
	}
	for name := range state.dirs {
		if name == dir || name == "" {
			continue
		}
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		rest := strings.TrimPrefix(name, prefix)
		if rest == "" || strings.Contains(rest, "/") {
			continue
		}
		if seen[rest] {
			continue
		}
		seen[rest] = true
		items = append(items, map[string]any{"name": rest, "kind": "dir"})
	}
	sort.Slice(items, func(i, j int) bool { return items[i]["name"].(string) < items[j]["name"].(string) })
	if items == nil {
		items = []map[string]any{}
	}
	return items
}

func sortedFilePaths(files map[string]cas.Entry) []string {
	keys := mapKeys(files)
	sort.Strings(keys)
	return keys
}
func mapKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
func copyFiles(in map[string]cas.Entry) map[string]cas.Entry {
	out := map[string]cas.Entry{}
	for k, v := range in {
		out[k] = v
	}
	return out
}
func copyDirs(in map[string]bool) map[string]bool {
	out := map[string]bool{}
	for k, v := range in {
		out[k] = v
	}
	return out
}
func addParentDirs(dirs map[string]bool, dir string) {
	for {
		if dir == "" || dir == "." {
			dirs[""] = true
			return
		}
		dirs[dir] = true
		parent := path.Dir(dir)
		if parent == dir {
			return
		}
		dir = parent
	}
}
func sortedDirs(dirs map[string]bool) []string {
	keys := mapKeys(dirs)
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })
	return keys
}
func containsOp(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

const (
	hostDirPerm      os.FileMode = 0o755
	hostFilePerm     os.FileMode = 0o644
	hostExecFilePerm os.FileMode = 0o755
)

func atomicHostWrite(hostRoot, rel string, content []byte, exec bool) (err error) {
	root, err := os.OpenRoot(hostRoot)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := root.Close(); err == nil && closeErr != nil {
			err = closeErr
		}
	}()
	dir := path.Dir(rel)
	if dir == "." {
		dir = ""
	}
	if dir != "" {
		if err := root.MkdirAll(dir, hostDirPerm); err != nil {
			return err
		}
	}
	mode := hostFilePerm
	if exec {
		mode = hostExecFilePerm
	}
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		return err
	}
	tmpName := "." + path.Base(rel) + ".reassay-" + hex.EncodeToString(random[:])
	tmpPath := tmpName
	if dir != "" {
		tmpPath = dir + "/" + tmpName
	}
	f, err := root.OpenFile(tmpPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err = f.Write(content); err != nil {
		_ = f.Close()
		_ = root.Remove(tmpPath)
		return err
	}
	if err = f.Sync(); err != nil {
		_ = f.Close()
		_ = root.Remove(tmpPath)
		return err
	}
	if err = f.Close(); err != nil {
		_ = root.Remove(tmpPath)
		return err
	}
	if err = root.Rename(tmpPath, rel); err != nil {
		_ = root.Remove(tmpPath)
		return err
	}
	return nil
}
