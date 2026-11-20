package bash

// 原子执行：一个 Atom 要么是被拦截的指令，要么是白名单里的外部程序。
//
// cwd 是这次调用的视角（世界相对路径，空＝根）。它是**调用级**的：真 bash
// 工具每次调用都是新进程，cd 不带到下一次。cd 自己会返回新的视角。
//
// 入链不在这里做。同一次工具调用拆出来的几个原子要共用一个 group，所以
// 记账（顺序、分组、段号）归 FS manager。

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"reassay/world"
)

// Run 执行一个原子，返回输出、退出码、要入链的指令对，以及这一步之后的视角。
//
// `!` 只动退出码；`( )` 的结束标记可能把视角退回进入时的位置。两者都不动
// 逆元：要撤销的仍然是这一步实际写下的东西。
func Run(ctx context.Context, w *world.World, atom Atom, cwd string) (string, int, []world.Pair, string, error) {
	if atom.leave != nil {
		return leaveScope(atom, cwd)
	}
	for _, entered := range atom.enters {
		entered.base = cwd
		entered.entered = true
	}

	text, exit, pairs, next, err := execute(ctx, w, atom, cwd)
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
func execute(ctx context.Context, w *world.World, atom Atom, cwd string) (string, int, []world.Pair, string, error) {
	if atom.Step != nil && atom.Step.kind == stepCd {
		next, err := changeDir(w, atom.Step.path, cwd)
		return "", 0, nil, next, err
	}
	if atom.External != nil {
		text, exit, pairs, err := runExternal(ctx, w, cwd, atom.External, atom.Env)
		return text, exit, pairs, cwd, err
	}
	out, pairs, err := exec(w, atom.Step, cwd)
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
func changeDir(w *world.World, path, cwd string) (string, error) {
	next, err := cdStep(cwd, path)
	if err != nil {
		return cwd, err
	}
	if next == "" {
		return "", nil
	}
	isDir, err := w.IsDir(next)
	if err != nil || !isDir {
		return cwd, fmt.Errorf("cd: %s: no such directory", path)
	}
	return next, nil
}
