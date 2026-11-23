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
		return fmt.Errorf("%s 不是真实目录（%s）", world.StateDir, state.Mode())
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

var ErrWorldMayBeDirty = errors.New("外部程序已经改动世界，但这次改动无法记账")

func stateTamperedError(before, after world.StateFingerprint) error {
	changed := after.Changed(before)
	var b strings.Builder
	b.WriteString("外部程序返回后，.reassay/ 的状态指纹变了。这次外部程序的改动没有记入指令链。\n\n")
	if len(changed) == 0 {
		b.WriteString("变了的文件：无法逐文件定位（汇总摘要变了，但逐文件对比没有差异；可能是测试桩，或扫描期间状态又被并发改了）。\n")
	} else {
		b.WriteString("变了的文件：\n")
		for index, path := range changed {
			if index == 10 {
				fmt.Fprintf(&b, "  …（还有 %d 个）\n", len(changed)-10)
				break
			}
			fmt.Fprintf(&b, "  .reassay/%s\n", path)
		}
	}
	b.WriteString("\n为什么危险：.reassay/ 是可逆性的根——chain.jsonl 记着每条指令的逆元，hidden/ 存着被 rm 搬走的旧字节，objects/ 存着前像。外部程序（或它启动的子进程）改了这里的字节，已记下的逆元就会和真实世界对不上：undo 会还原出错误的内容，或者把世界外的字节写进来。\n")

	chainChanged := false
	for _, path := range changed {
		if path == "chain.jsonl" {
			chainChanged = true
		}
	}
	b.WriteString("\n恢复：")
	if chainChanged {
		b.WriteString("chain.jsonl 本身已经变了或没了，不要在这个工程上继续 undo。先从版本库/备份恢复 .reassay/，核对链尾 seq/cmd 与你记得的最后一次操作一致之后，再继续。")
	} else {
		b.WriteString("chain.jsonl 不在上面，链本身可能还完整：先把整个 .reassay/ 复制到工程外留证，核对链尾记录的 seq/cmd 与你记得的最后一次操作是否一致；一致就从链尾逐条 undo 并核对结果，不一致就以版本库/备份里的 .reassay/ 为准。")
	}
	return fmt.Errorf("%w\n\n%s", ErrWorldMayBeDirty, b.String())
}

func linkTamperedError(added []string) error {
	var b strings.Builder
	b.WriteString("外部程序在世界里新建了链接（符号链接/目录联接），这次改动没有记入指令链：\n")
	for index, path := range added {
		if index == 10 {
			fmt.Fprintf(&b, "  …（还有 %d 个）\n", len(added)-10)
			break
		}
		fmt.Fprintf(&b, "  %s\n", path)
	}
	b.WriteString("\n为什么危险：世界的路径解析依赖「解析后仍在根目录之下」。链接会让后续的 open/read/write 穿过世界根，逆元可能落到世界之外，导致撤销不可逆，甚至改坏宿主机的文件。\n")
	b.WriteString("\n恢复：先删掉这些链接（它们没进链，undo 不管它们），再检查链接指向的目标有没有被外部程序改过；改过的话用链接创建前的备份或版本库恢复目标文件。")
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
		return "", 1, nil, fmt.Errorf("无法确定外部命令的文件记账上限，拒绝运行：%w", err)
	}
	before, err := w.Capture()
	if err != nil {
		return "", 1, nil, err
	}
	if len(before.Files) > limit {
		return "", 1, nil, fmt.Errorf("世界里有 %d 个文件，超过外部命令一次记账的上限 %d（环境变量 REASSAY_MAX_FILES）。外部命令每次要在前后各读一遍世界，文件越多启动越慢；把 REASSAY_MAX_FILES 调大（正整数，如 500000）或缩小工程范围后再试。程序没有运行，世界没有被改动", len(before.Files), limit)
	}

	if err := resetScratch(w); err != nil {
		return "", 1, nil, fmt.Errorf("运行外部程序之前无法归零 .reassay/tmp：%w；拒绝运行，避免在状态不明时改世界", err)
	}
	linksBefore, err := scanLinks(w)
	if err != nil {
		return "", 1, nil, fmt.Errorf("运行外部程序之前无法扫描世界里的链接：%w；拒绝运行，避免后续路径穿出世界", err)
	}
	beforeFingerprint, err := takeFingerprint(w)
	if err != nil {
		return "", 1, nil, fmt.Errorf("运行外部程序之前无法给 .reassay/ 算指纹：%w；拒绝运行（读不到的文件不能跳过，跳过就等于给攻击者留洞）", err)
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
		return text, 1, nil, errors.Join(ErrWorldMayBeDirty, fmt.Errorf("外部程序返回后无法归零 .reassay/tmp：%w；这次改动没有记入指令链", err))
	}
	afterFingerprint, err := takeFingerprint(w)
	if err != nil {
		return text, 1, nil, errors.Join(ErrWorldMayBeDirty, fmt.Errorf("外部程序返回后无法给 .reassay/ 算指纹：%w；这次改动没有记入指令链（无法确认可逆性的根没被碰过）", err))
	}
	if beforeFingerprint.Digest != afterFingerprint.Digest {
		return text, 1, nil, stateTamperedError(beforeFingerprint, afterFingerprint)
	}
	linksAfter, err := scanLinks(w)
	if err != nil {
		return text, 1, nil, errors.Join(ErrWorldMayBeDirty, fmt.Errorf("外部程序返回后无法扫描世界里的链接：%w；不能确认它没把路径带出世界，这次改动没有记入指令链", err))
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
