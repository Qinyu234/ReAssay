package bash

// 词表是**封闭**的：这份文件列出「被拦截的 bash」认识的全部动词。
//
// 语义写在 core/FILESYSTEM.md（状态、足迹、逆元、义务）。两边必须一一对应：
// TestVocabularyIsDocumented 拿本文件的清单去核对文档，TestEveryVerbParses
// 拿样例脚本去核对解析器。新增一个动词而没写进这三处，测试会红。

// Verbs 是 step 层认识的动词（能单独成段的那些）。
func Verbs() []string {
	return []string{
		"echo", "cat", "ls", "grep", "head", "tail", "wc",
		"find", "diff", "pwd",
		"touch", "rm", "rmdir", "mkdir", "cp", "mv",
		"sed", "cd",
	}
}

// PipeVerbs 是只能出现在管道里的动词（`cat a | sort`）。
// 它们天然只读：管道的右侧若要落盘，必须另接一个 `>`。
func PipeVerbs() []string {
	return []string{"cat", "grep", "sort", "uniq", "cut", "head", "tail", "wc"}
}

// Operators 是连接原子的算子。`&&` 和 `||` 的逆元是条件逆元：
// 它作用在**已执行序列**上，不在语法树上。
//
// `!` 只反转退出码；`( )` 与 `{ }` 是复合命令的边界。它们都不产生自己的
// 链记录：里面的原子照常一条一条入链，共享同一个 group。
func Operators() []string {
	return []string{";", "&&", "||", "|", "!", "(", ")", "{", "}"}
}

// Denied 是明确不接的东西：认不出就拒绝，不降级到真 shell。
func Denied() []string {
	return []string{
		"&", "!!", "$()", "${}", "``", "2>", "<<", "printf", "tee", "*", "?", "[",
	}
}
