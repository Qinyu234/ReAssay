package bash

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	osexec "os/exec"
	"path/filepath"
	"sort"
	"strings"

	"reassay/world"
)

var toolchainPrograms = map[string]bool{
	"python3": true, "uv": true, "pytest": true,
	"node": true, "npm": true, "npx": true, "pnpm": true, "yarn": true, "tsc": true,
	"go": true, "gofmt": true,
	"cargo": true, "rustc": true, "rustup": true,
	"java": true, "javac": true, "jar": true,
	"clang": true, "clang++": true, "cl": true,
}

var effectPrograms = map[string]bool{
	"git":    true,
	"docker": true, "docker-compose": true, "kubectl": true, "helm": true,
	"kind": true, "k3s": true,
	"curl": true,
}

var takeFingerprint = func(w *world.World) (world.StateFingerprint, error) {
	return w.ScanFingerprint()
}

func resetScratch(w *world.World) error {
	state, err := os.Lstat(w.State())
	if err != nil {
		return err
	}
	if !state.IsDir() || state.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%s is not a real directory (%s)", world.StateDir, state.Mode())
	}
	scratch := filepath.Join(w.State(), "tmp")
	if err := os.RemoveAll(scratch); err != nil {
		return err
	}
	return os.MkdirAll(scratch, 0o755)
}

func scanLinks(w *world.World) ([]string, error) {
	var links []string
	err := filepath.WalkDir(w.Root(), func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == w.Root() {
			return nil
		}
		if strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			relative, err := filepath.Rel(w.Root(), path)
			if err != nil {
				return err
			}
			links = append(links, filepath.ToSlash(relative))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(links)
	return links, nil
}

func linksAdded(before, after []string) []string {
	seen := make(map[string]bool, len(before))
	for _, path := range before {
		seen[path] = true
	}
	var added []string
	for _, path := range after {
		if !seen[path] {
			added = append(added, path)
		}
	}
	return added
}

var ErrWorldMayBeDirty = errors.New("an external program changed the world, but this change cannot be recorded")

func stateTamperedError(before, after world.StateFingerprint) error {
	changed := after.Changed(before)
	var b strings.Builder
	b.WriteString("After the external program returned, the .reassay/ state fingerprint changed. This external change was not recorded in the command chain.\n\n")
	if len(changed) == 0 {
		b.WriteString("Changed files: cannot locate them file by file (the aggregate digest changed, but the per-file comparison shows no difference; this may be a test stub, or the state was concurrently modified during the scan).\n")
	} else {
		b.WriteString("Changed files:\n")
		for index, path := range changed {
			if index == 10 {
				fmt.Fprintf(&b, "  ... (and %d more)\n", len(changed)-10)
				break
			}
			fmt.Fprintf(&b, "  .reassay/%s\n", path)
		}
	}
	b.WriteString("\nWhy this is dangerous: .reassay/ is the root of reversibility - chain.jsonl records the inverse of every command, hidden/ stores the old bytes moved away by rm, and objects/ stores preimages. If an external program (or a subprocess it started) changes the bytes here, the recorded inverses no longer match the real world: undo would restore the wrong content, or write in bytes from outside the world.\n")

	chainChanged := false
	for _, path := range changed {
		if path == "chain.jsonl" {
			chainChanged = true
		}
	}
	b.WriteString("\nRecovery: ")
	if chainChanged {
		b.WriteString("chain.jsonl itself has changed or is gone; do not run any more undo on this project. First restore .reassay/ from version control or a backup, verify that the chain tail's seq/cmd match the last operation you remember, and only then continue.")
	} else {
		b.WriteString("chain.jsonl is not listed above, so the chain itself may still be intact: first copy the whole .reassay/ outside the project as evidence, and check whether the chain tail's recorded seq/cmd match the last operation you remember. If they match, undo from the tail one record at a time and verify each result; if not, trust the .reassay/ from version control or the backup.")
	}
	return fmt.Errorf("%w\n\n%s", ErrWorldMayBeDirty, b.String())
}

func linkTamperedError(added []string) error {
	var b strings.Builder
	b.WriteString("After the external program returned, new links (symlinks/directory junctions) were created in the world; this change was not recorded in the command chain:\n")
	for index, path := range added {
		if index == 10 {
			fmt.Fprintf(&b, "  ... (and %d more)\n", len(added)-10)
			break
		}
		fmt.Fprintf(&b, "  %s\n", path)
	}
	b.WriteString("\nWhy this is dangerous: path resolution in the world relies on \"the resolved path still being below the root\". A link can make later open/read/write calls pass through the world root, so an inverse may land outside the world, making undo irreversible or even corrupting files on the host machine.\n")
	b.WriteString("\nRecovery: delete these links first (they never entered the chain, so undo does not handle them), then check whether the link targets were changed by the external program; if so, restore the target files from a backup taken before the link was created, or from version control.")
	return fmt.Errorf("%w\n\n%s", ErrWorldMayBeDirty, b.String())
}

func externalArgs(tokens []Token) ([]string, []string, bool) {
	args, err := words(tokens)
	if err != nil || len(args) == 0 {
		return nil, nil, false
	}
	index := 0
	for index < len(args) && isAssignment(args[index]) {
		index++
	}
	if index == len(args) || !isProgram(args[index]) {
		return nil, nil, false
	}
	env := append([]string(nil), args[:index]...)
	return args[index:], env, true
}

func isProgram(name string) bool {
	if Supported(name) {
		return true
	}
	return strings.HasPrefix(name, "./") && len(name) > 2
}

func Supported(name string) bool {
	return toolchainPrograms[name] || effectPrograms[name]
}

func Toolchain(name string) bool { return toolchainPrograms[name] }

func isAssignment(word string) bool {
	name, _, ok := strings.Cut(word, "=")
	if !ok || name == "" {
		return false
	}
	for index, r := range name {
		letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '_'
		if index == 0 && !letter {
			return false
		}
		if !letter && !(r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

func childEnv(w *world.World, extra []string) []string {
	scratch := filepath.Join(w.State(), "tmp")
	if err := os.MkdirAll(scratch, 0o755); err != nil {
		scratch = ""
	}
	overrides := map[string]string{}
	if scratch != "" {
		overrides["TMP"], overrides["TEMP"], overrides["TMPDIR"] = scratch, scratch, scratch
	}
	for _, item := range extra {
		name, value, ok := strings.Cut(item, "=")
		if ok {
			overrides[name] = value
		}
	}

	env := make([]string, 0, len(os.Environ())+len(overrides))
	for _, item := range os.Environ() {
		name, _, ok := strings.Cut(item, "=")
		if ok {
			if _, replaced := overrides[strings.ToUpper(name)]; replaced {
				continue
			}
		}
		env = append(env, item)
	}
	for name, value := range overrides {
		env = append(env, name+"="+value)
	}
	return env
}

func runExternal(ctx context.Context, w *world.World, cwd string, mount Mount, args, env []string) (string, int, []world.Pair, error) {
	limit, err := world.MaxFiles()
	if err != nil {
		return "", 1, nil, fmt.Errorf("cannot determine the file accounting limit for external commands; refusing to run: %w", err)
	}
	before, err := w.Capture()
	if err != nil {
		return "", 1, nil, err
	}
	if len(before.Files) > limit {
		return "", 1, nil, fmt.Errorf("the world has %d files, more than the per-run accounting limit for external commands %d (environment variable REASSAY_MAX_FILES). Each external command reads the whole world before and after the run, so startup gets slower as the file count grows; raise REASSAY_MAX_FILES (a positive integer, e.g. 500000) or narrow the project scope and try again. The program was not run and the world was not changed", len(before.Files), limit)
	}

	if err := resetScratch(w); err != nil {
		return "", 1, nil, fmt.Errorf("cannot reset .reassay/tmp before running the external program: %w; refusing to run, to avoid changing the world while the state is unclear", err)
	}
	linksBefore, err := scanLinks(w)
	if err != nil {
		return "", 1, nil, fmt.Errorf("cannot scan the world's links before running the external program: %w; refusing to run, to avoid later paths escaping the world", err)
	}
	beforeFingerprint, err := takeFingerprint(w)
	if err != nil {
		return "", 1, nil, fmt.Errorf("cannot fingerprint .reassay/ before running the external program: %w; refusing to run (unreadable files must not be skipped, since skipping them leaves a hole for an attacker)", err)
	}

	cmd := osexec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = filepath.Join(w.Root(), filepath.FromSlash(cwd))
	cmd.Env = childEnv(w, env)

	effectResource, observesEffect := effectKind(args[0])
	effectDir := cmd.Dir
	var effectBefore resourceState
	if observesEffect {
		effectBefore = observeResources(ctx, effectResource, effectDir)
	}

	output, runErr := cmd.CombinedOutput()
	text := HideHostRootText(w, mount, string(output))

	if err := resetScratch(w); err != nil {
		return text, 1, nil, errors.Join(ErrWorldMayBeDirty, fmt.Errorf("cannot reset .reassay/tmp after the external program returned: %w; this change was not recorded in the command chain", err))
	}
	afterFingerprint, err := takeFingerprint(w)
	if err != nil {
		return text, 1, nil, errors.Join(ErrWorldMayBeDirty, fmt.Errorf("cannot fingerprint .reassay/ after the external program returned: %w; this change was not recorded in the command chain (cannot confirm the root of reversibility was untouched)", err))
	}
	if beforeFingerprint.Digest != afterFingerprint.Digest {
		return text, 1, nil, stateTamperedError(beforeFingerprint, afterFingerprint)
	}
	linksAfter, err := scanLinks(w)
	if err != nil {
		return text, 1, nil, errors.Join(ErrWorldMayBeDirty, fmt.Errorf("cannot scan the world's links after the external program returned: %w; cannot confirm it did not take a path outside the world, so this change was not recorded in the command chain", err))
	}
	if added := linksAdded(linksBefore, linksAfter); len(added) > 0 {
		return text, 1, nil, linkTamperedError(added)
	}

	after, err := w.Capture()
	if err != nil {
		return text, 1, nil, err
	}
	pairs, err := w.MergeExternal(before, after)
	if err != nil {
		return text, 1, nil, err
	}

	if observesEffect {
		effectAfter := observeResources(ctx, effectResource, effectDir)
		for _, effect := range effectFor(args[0], args, cwd, effectBefore, effectAfter) {
			if pair, pairErr := world.EffectPair(effect); pairErr == nil {
				pairs = append(pairs, pair)
			}
		}
	}

	if runErr != nil {
		var exitErr *osexec.ExitError
		if errors.As(runErr, &exitErr) {
			return text, exitErr.ExitCode(), pairs, nil
		}
		return text, 1, pairs, runErr
	}
	return text, 0, pairs, nil
}
