package bash

func Verbs() []string {
	return []string{
		"echo", "cat", "ls", "grep", "head", "tail", "wc",
		"find", "diff", "pwd",
		"touch", "rm", "rmdir", "mkdir", "cp", "mv",
		"sed", "cd",
	}
}

func PipeVerbs() []string {
	return []string{"cat", "grep", "sort", "uniq", "cut", "head", "tail", "wc"}
}

func Operators() []string {
	return []string{";", "&&", "||", "|", "!", "(", ")", "{", "}"}
}

func Denied() []string {
	return []string{
		"&", "!!", "$()", "${}", "``", "2>", "<<", "printf", "tee", "*", "?", "[",
	}
}
