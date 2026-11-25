package agent

import (
	"encoding/json"

	"reassay/llm"
)

func BashTool() llm.Tool {
	return llm.Tool{
		Name: "bash",
		Description: "Run a command in the workspace. This is an intercepted bash " +
			"subset, not a real shell: " +
			("it reads and writes files reversibly and every write is reco" +
				"rded with its inverse. ") +
			("Supported: cat, ls, grep, head, tail, wc, find, diff, pwd, c" +
				"d, echo, touch, cp, mv, rm, mkdir [-p], rmdir, sed -i, ") +
			"pipes over cat/grep/sort/uniq/cut/head/tail/wc, redirects > and >>, " +
			"and the operators ; && || on one line. " +
			("External programs are allowed and their file changes are rec" +
				"orded too, but only six toolchains: ") +
			("python3 (uv, pytest), TypeScript/JavaScript (node, npm, npx," +
				" pnpm, yarn, tsc), Go (go, gofmt), ") +
			("Rust (cargo, rustc, rustup), Java (java, javac, jar), C/C++ " +
				"(clang, clang++), plus git. ") +
			("Anything else — dotnet, swift, kotlinc, make, cmake, gcc, cu" + "rl, plain `python` — is refused; ") +
			"./executables in the workspace are allowed. " +
			("Not supported: other programs, background &, command substit" + "ution, variable expansion, ") +
			"and paths starting with a dot. " +
			("Returns stdout plus the exit code; output is truncated to th" + "e last 2000 lines or 50KB."),

		Parameters: json.
			RawMessage("{\n\t\t\t\"type\": \"object\",\n\t\t\t\"properties\": {\n\t\t\t\t\"command\": {\"t" +
				"ype\": \"string\", \"description\": \"Command to execute\"}\n\t\t\t},\n\t" +
				"\t\t\"required\": [\"command\"]\n\t\t}"),
	}
}
