package agent

// SystemBash 是**临时**的执行器：直接跑系统 bash。
//
// 这不是最终形态。你要接的是可逆 bash（每条指令都能反做），
// 那个实现不在这个仓库里，所以这里先用系统 bash 把循环跑通。
// 它没有逆元，也不记录前像，所以它不满足「可重建」——只是脚手架。
//
// 换掉它只需要实现 Executor 这一个方法。

import (
	"context"
	"os/exec"
	"runtime"
)

type SystemBash struct {
	// Dir 是工作目录。空表示当前目录。
	Dir string
}

func (b SystemBash) Run(ctx context.Context, command string) Result {
	name, args := shell(command)
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = b.Dir
	out, err := cmd.CombinedOutput()
	res := Truncate(string(out))
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			res.ExitCode = ee.ExitCode()
		} else {
			res.ExitCode = -1
			if res.Output == "" {
				res.Output = err.Error()
			}
		}
	}
	return res
}

func shell(command string) (string, []string) {
	if runtime.GOOS == "windows" {
		return "cmd", []string{"/c", command}
	}
	return "bash", []string{"-c", command}
}
