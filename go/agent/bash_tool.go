package agent

import (
	"encoding/json"
	"fmt"
	"strings"

	"reassay/llm"
)

func BashTool() llm.Tool {
	return llm.Tool{
		Name: "bash",
		Description: "Run a command in the workspace. This is an intercepted bash subset, not a real shell: " +
			"it reads and writes files reversibly and every write is recorded with its inverse. " +
			"Supported: cat, ls, grep, head, tail, wc, find, diff, pwd, cd, echo, touch, cp, mv, rm, mkdir [-p], rmdir, sed -i, " +
			"pipes over cat/grep/sort/uniq/cut/head/tail/wc, redirects > and >>, " +
			"and the operators ; && || on one line. " +
			"External programs are allowed and their file changes are recorded too, but only six toolchains: " +
			"python3 (uv, pytest), TypeScript/JavaScript (node, npm, npx, pnpm, yarn, tsc), Go (go, gofmt), " +
			"Rust (cargo, rustc, rustup), Java (java, javac, jar), C/C++ (clang, clang++), plus git. " +
			"Anything else — dotnet, swift, kotlinc, make, cmake, gcc, curl, plain `python` — is refused; " +
			"./executables in the workspace are allowed. " +
			"Not supported: other programs, background &, command substitution, variable expansion, " +
			"and paths starting with a dot. " +
			"Returns stdout plus the exit code; output is truncated to the last 2000 lines or 50KB.",
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"command": {"type": "string", "description": "Command to execute"}
			},
			"required": ["command"]
		}`),
	}
}
