package bash

// 外部程序：cargo/go/npm/python/git… 这些不能逐条拦截（它们自己就是编译器、
// 包管理器、版本库）。做法是「前后两张快照 + diff 补账」：跑之前把世界拍一张
// 快照（字节进对象库），跑完再拍一张，变动的每个文件补成一条带逆元的指令。
//
// 代价：一次命令要把世界读一遍。世界大就慢，所以有上限，不会悄悄不记账。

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

// maxExternalFiles 是外部命令能记账的世界规模上限。超过就拒绝，而不是
// 跑完之后悄悄丢掉逆元。
const maxExternalFiles = 5000

// defaultPrograms 是默认白名单。它是「能跑」的名单，不是「安全」的名单：
// 白名单里的程序可以读写世界里的任何文件，改动会被记成指令。
var defaultPrograms = map[string]bool{
	"cargo": true, "rustc": true, "rustup": true,
	"go": true, "gofmt": true,
	"node": true, "npm": true, "npx": true, "pnpm": true, "yarn": true, "bun": true, "deno": true,
	"python": true, "python3": true, "py": true, "pip": true, "pip3": true, "uv": true, "pytest": true,
	"git":  true,
	"java": true, "javac": true, "jar": true, "mvn": true, "gradle": true,
	"dotnet": true, "swift": true, "kotlinc": true,
	"gcc": true, "g++": true, "clang": true, "make": true, "cmake": true,
	"curl": true,
}

// takeFingerprint 是护栏的接缝：默认是 world.ScanFingerprint，也就是
// World.Fingerprint 的实现。测试把它换成「第一次返回 A、第二次返回 B」，
// 就能在没有真实篡改的情况下验证「拒绝运行、不记账」这条路径。
var takeFingerprint = func(w *world.World) (world.StateFingerprint, error) {
	return w.ScanFingerprint()
}

// resetScratch 把 .reassay/tmp 归零。
//
// 临时目录是外部程序的草稿纸，不属于可逆性的根：编译器在 TMP 里留几个临时
// 文件不该触发「状态被篡改」。跑前跑后都清掉，指纹就能覆盖 .reassay/ 的
// 全部内容，而不必把 tmp 排除在外——排除一个子树，就多一个能藏东西的地方。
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

// scanLinks 列出世界根下全部符号链接和目录联接（世界相对路径、`/` 分隔、
// 已排序）。不跟随链接；点开头的路径不在世界里，也不进结果。
//
// 它是外部程序护栏的接缝：测试里可以直接构造一个链接，断言它被扫出来。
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
			// .git/.reassay/.env 都不在世界里；遍历它们既慢又没意义。
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		// Windows 的目录联接在 Go 里是 ModeIrregular，不是 ModeDir；
		// WalkDir 因此不会跟进去，正好在这里记一笔。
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

// linksAdded 返回跑完之后新出现的链接。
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

// ErrWorldMayBeDirty 表示外部程序已经跑过，但我们无法确认它没碰过可逆性的根。
//
// 调用方拿到它必须**保留** pending 记号：世界可能已经脏了，而链上没记录。
var ErrWorldMayBeDirty = errors.New("外部程序已经改动世界，但这次改动无法记账")

// stateTamperedError 是状态指纹对不上时的拒绝文案。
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

// linkTamperedError 是外部程序在世界里新建链接时的拒绝文案。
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

// externalArgs 判断一段 token 是不是外部程序调用；是就返回 argv 和环境前缀。
//
// 只认第一个词：`go test ./...` 可以，`go test && echo ok` 也行——&& 在
// 解析层就拆成两个原子了。`./app` 也算。`NAME=value cmd` 的前缀照 bash：
// 只在后面确实是白名单程序时才当环境变量，否则就是一句认不出的命令。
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

// isProgram 是白名单本身：能跑的程序名，或者世界里的可执行文件。
func isProgram(name string) bool {
	if defaultPrograms[name] {
		return true
	}
	return strings.HasPrefix(name, "./") && len(name) > 2
}

// isAssignment 认 `NAME=value`（value 可以为空）。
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

// childEnv 是外部程序的环境：继承本进程，临时目录换到状态目录下。
//
// 临时目录放进 .reassay/tmp：点开头，所以在世界之外（不进快照、不进链），
// 但和外部的临时目录保持距离——本机的沙箱会拒掉系统临时目录的写入，
// 编译器一写不进缓存就失败。命令行上的 NAME=value 覆盖它。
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

// runExternal 跑一个外部程序，返回它的输出、退出码和补出来的指令对。
//
// 它在视角目录里跑（和 bash 一样），但改动是按世界根记的：快照从头到尾都是
// 整个世界的。入链由调用方做：同一次工具调用的几个原子要共用一个 group。
//
// 输出在这里就过一遍 HideHostRootText：编译器、解释器、`cd` 都会把真实
// cwd 写进 stdout/stderr，那是模型可见面里唯一还会漏宿主根的入口。所有
// return 共用一个 text，所以每条分支都已经被换过。
func runExternal(ctx context.Context, w *world.World, cwd string, mount Mount, args, env []string) (string, int, []world.Pair, error) {
	before, err := w.Capture()
	if err != nil {
		return "", 1, nil, err
	}
	if len(before.Files) > maxExternalFiles {
		return "", 1, nil, fmt.Errorf("世界里有 %d 个文件，超过外部命令的记账上限 %d；先缩小工程，否则这次改动不会进链", len(before.Files), maxExternalFiles)
	}

	// 护栏的时序：快照之后、程序之前取一次指纹；程序一返回、diff 之前再取
	// 一次。Capture 会往 objects/ 里写前像，所以指纹必须排在它后面，否则
	// 会把我们自己的记账当成篡改。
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
	output, runErr := cmd.CombinedOutput()
	// 从这里开始只碰 text：宿主根在进入任何返回路径之前就已经换成虚拟坐标。
	text := HideHostRootText(w, mount, string(output))

	// 指纹对不上就立刻停：不再 Capture、不再 MergeExternal，绝不往一条可能
	// 已被篡改的链里追加记录。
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

	if runErr != nil {
		var exitErr *osexec.ExitError
		if errors.As(runErr, &exitErr) {
			return text, exitErr.ExitCode(), pairs, nil
		}
		return text, 1, pairs, runErr
	}
	return text, 0, pairs, nil
}
