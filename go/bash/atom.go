package bash

// 原子执行：一个 Atom 要么是被拦截的指令，要么是白名单里的外部程序。
//
// cwd 是这次调用的视角，永远是虚拟绝对路径（见 namespace.go）。它是
// **调用级**的：真 bash 工具每次调用都是新进程，cd 不带到下一次。cd 自己
// 会返回新的视角。
//
// 入链不在这里做。同一次工具调用拆出来的几个原子要共用一个 group，所以
// 记账（顺序、分组、段号）归 FS manager。

import (
	"context"
	"errors"
	"strings"

	"reassay/world"
)

// Run 执行一个原子，返回输出、退出码、要入链的指令对，以及这一步之后的视角。
//
// `!` 只动退出码；`( )` 的结束标记可能把视角退回进入时的位置。两者都不动
// 逆元：要撤销的仍然是这一步实际写下的东西。
//
// mount 是必需的：没有「不挂载」的模式，路径一律按虚拟命名空间解析。
// 调用方（filesystem.New）负责保证它是合法挂载点。
func Run(ctx context.Context, w *world.World, atom Atom, cwd string, mount Mount) (string, int, []world.Pair, string, error) {
	if atom.leave != nil {
		return leaveScope(atom, cwd)
	}
	for _, entered := range atom.enters {
		entered.base = cwd
		entered.entered = true
	}

	text, exit, pairs, next, err := execute(ctx, w, atom, cwd, mount)
	err = HideHostRootWorld(w, err)
	if atom.negate && !errors.Is(err, ErrWorldMayBeDirty) {
		ok := err == nil && exit == 0
		if err != nil {
			// 取反把失败变成成功，但失败的原因不能吞掉：它本来是 stderr。
			text = appendLine(text, err.Error())
			err = nil
		}
		if ok {
			exit = 1
		} else {
			exit = 0
		}
	}
	atom.record(exit, err)
	return text, exit, pairs, next, err
}

// execute 是 Run 的本体：分派到指令、外部程序或 cd。
func execute(ctx context.Context, w *world.World, atom Atom, cwd string, mount Mount) (string, int, []world.Pair, string, error) {
	if atom.Step != nil && atom.Step.kind == stepCd {
		next, err := changeDir(w, mount, atom.Step.path, cwd)
		return "", 0, nil, next, err
	}
	if atom.External != nil {
		// 外部程序要有真实的运行目录。挂在根/账户层时那里没有字节，按 N1
		// 报不存在；挂载点之下则把视角换回世界相对路径再跑。
		layer, relative, ok := mount.Locate(cwd)
		if !ok || layer != LayerTree {
			return "", 1, nil, cwd, noSuch(cwd)
		}
		// mount 一路传进去：外部程序打印的宿主 cwd 在那里就换成虚拟坐标，
		// 不管是 stdout、stderr，还是被 `!` 取反后当 stderr 拼回来的那一段。
		text, exit, pairs, err := runExternal(ctx, w, relative, mount, atom.External, atom.Env)
		return text, exit, pairs, cwd, err
	}
	out, pairs, err := exec(w, atom.Step, cwd, mount)
	if err != nil {
		return out, 1, pairs, cwd, err
	}
	return out, 0, pairs, cwd, nil
}

// leaveScope 是复合命令的结束标记：只回传整组的结果，必要时回退视角。
//
// 整组没执行（前面的 && / || 把它跳过了）时保持**透明**：回传上一次执行
// 的结果，既不改视角，也不改后面 && / || 的判断。
func leaveScope(atom Atom, cwd string) (string, int, []world.Pair, string, error) {
	s := atom.leave
	exit, err := 0, error(nil)
	next := cwd
	if s.entered {
		exit, err = s.lastExit, s.lastErr
		if s.negate {
			ok := err == nil && exit == 0
			if ok {
				exit, err = 1, nil
			} else {
				exit, err = 0, nil
			}
		}
		// cd 的作用域：子 shell 回到进入时的视角，花括号组留在原地。
		if s.subshell {
			next = s.base
		}
	} else if atom.state != nil {
		exit, err = atom.state.lastExit, atom.state.lastErr
	}
	atom.record(exit, err)
	return "", exit, nil, next, err
}

// record 把这一步的结果记到作用域链和整条脚本的「上一次结果」里。
func (a Atom) record(exit int, err error) {
	if a.scope != nil {
		for s := a.scope; s != nil; s = s.parent {
			s.lastExit, s.lastErr = exit, err
		}
	}
	if a.state != nil {
		a.state.lastExit, a.state.lastErr = exit, err
	}
}

// appendLine 把错误文案接到输出后面，当 stderr 用。
func appendLine(text, extra string) string {
	if text == "" {
		return extra
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text + extra
}

// changeDir 算出新视角。cd 到不存在的地方按 bash 的规矩报错，视角不动。
//
// 视角是虚拟绝对路径：
//   - 根与账户层是合成的，`cd` 进去总是成功；
//   - 挂载点本身不读盘（世界打开时就存在）；
//   - 挂载点之下问世界 IsDir；兄弟项目/宿主路径一律 ENOENT（N1）；
//   - `..` 的夹取在虚拟根处完成，越过挂载点继续向上到账户层/根（N2）。
//
// 逐段走，而不是先折叠再检查：`cd nope/..` 在真 bash 里是失败（它先 chdir
// 进 nope），先折叠会把它变成「成功的原地不动」。假装的 bash 也要在这一步
// 上像 bash——否则 `cd x/..` 就成了探测目录是否存在的手法，而我们要的是
// 「不存在」看起来就是不存在。
func changeDir(w *world.World, mount Mount, path, cwd string) (string, error) {
	// `cd` 不带参数回**项目根**，不是虚拟根：回到工作区才是这个动作在使用
	// 里的意思；回 `/` 是一次无用的跳转，还会让人误以为根就是工作目录。
	if path == "" {
		return mount.Start(), nil
	}

	current := cwd
	if strings.HasPrefix(path, "/") {
		current = "/"
	}
	for _, part := range strings.Split(path, "/") {
		switch part {
		case "", ".":
			continue
		case "..":
			current = parentOf(current)
		default:
			next := "/" + part
			if current != "/" {
				next = current + "/" + part
			}
			layer, relative, ok := mount.Locate(next)
			if !ok {
				return cwd, cdNoSuch(path)
			}
			if layer == LayerTree && relative != "" {
				isDir, err := w.IsDir(relative)
				if err != nil || !isDir {
					return cwd, cdNoSuch(path)
				}
			}
			current = next
		}
	}
	return current, nil
}

// parentOf 是虚拟路径的上一级；`/` 的上一级还是 `/`（N2 的夹取）。
func parentOf(virtual string) string {
	if virtual == "/" || virtual == "" {
		return "/"
	}
	if index := strings.LastIndex(virtual, "/"); index > 0 {
		return virtual[:index]
	}
	return "/"
}
