package bash

// 解析：一行 bash → 一个 step。解析不碰世界：路径、行号、参数形状都在这一步
// 定死；执行阶段只负责按 step 改世界或读世界。
//
// 认不出的东西一律报错（v1 的说法是 Unsupported），**不**降级到真 shell。

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type stepKind int

const (
	stepEcho stepKind = iota
	stepCat
	stepLs
	stepGrep
	stepHead
	stepWc
	stepFind
	stepDiff
	stepPwd
	stepTouch
	stepCp
	stepMv
	stepRm
	stepMkdir
	stepRmdir
	stepSed
	stepPipe
	stepCd
)

// write 报告这一步改不改世界。cd 只改视角，但也得和写排在同一个顺序里。
func (s *step) write() bool {
	switch s.kind {
	case stepTouch, stepCp, stepMv, stepRm, stepMkdir, stepRmdir, stepSed:
		return true
	}
	// cd 不在这里：δ(cd)=∅，它只改视角，不该占写锁、也不该留 pending 记号。
	return s.redirect != ""
}

type wcMode int

const (
	wcAll wcMode = iota
	wcLines
	wcWords
	wcBytes
)

type grepOpts struct {
	lineNumbers bool
	ignoreCase  bool
	invert      bool
}

type step struct {
	kind  stepKind
	path  string
	paths []string
	src   string
	dst   string
	text  []byte

	tail    bool
	lines   uint64
	parents bool

	needle string
	glob   string
	grep   grepOpts
	wc     wcMode

	scripts []string
	stages  []stage

	redirect string
	appendTo bool
	inner    *step
}

// stage 是管道里的一段。第一段必须有 stdout，后面的只读 stdin。
type stage struct {
	verb    string
	grep    grepOpts
	needle  string
	delim   string
	fields  []int
	count   uint64
	tail    bool
	wc      wcMode
	ordered bool
	reverse bool
	counted bool
}

// parseLine 解析一行。
func parseLine(line string) (*step, error) {
	tokens, err := Split(line)
	if err != nil {
		return nil, err
	}
	return parseTokens(tokens)
}

// parseTokens 解析已经切好词的一行。
func parseTokens(tokens []Token) (*step, error) {
	head, target, appendTo, redirected, err := splitRedirect(tokens)
	if err != nil {
		return nil, err
	}

	var parsed *step
	if hasPipe(head) {
		parsed, err = parsePipeline(head)
	} else {
		parsed, err = parseAction(head)
	}
	if err != nil {
		return nil, err
	}
	if !redirected {
		return parsed, nil
	}
	if !redirectable(parsed.kind) {
		return nil, errors.New("redirect needs a stdout command")
	}
	parsed.redirect = target
	parsed.appendTo = appendTo
	return parsed, nil
}

// splitRedirect 找出 `>`/`>>` 和它后面那个唯一的目标。
func splitRedirect(tokens []Token) (head []Token, target string, appendTo, found bool, err error) {
	at := -1
	for index, token := range tokens {
		if token.Kind != Redirect && token.Kind != RedirectAppend {
			continue
		}
		if at >= 0 {
			return nil, "", false, false, errors.New("redirect needs one target after the command")
		}
		at = index
		appendTo = token.Kind == RedirectAppend
	}
	if at < 0 {
		return tokens, "", false, false, nil
	}
	if at == 0 || at != len(tokens)-2 {
		return nil, "", false, false, errors.New("redirect needs one target after the command")
	}
	last := tokens[len(tokens)-1]
	if last.Kind != Word || last.Text == "" {
		return nil, "", false, false, errors.New("redirect needs one path")
	}
	return tokens[:at], last.Text, appendTo, true, nil
}

func hasPipe(tokens []Token) bool {
	for _, token := range tokens {
		if token.Kind == Pipe {
			return true
		}
	}
	return false
}

// redirectable 是白名单：pwd/ls/find 与所有写动词都不能重定向。
func redirectable(kind stepKind) bool {
	switch kind {
	case stepEcho, stepCat, stepHead, stepWc, stepGrep, stepDiff, stepPipe:
		return true
	}
	return false
}

// words 把 tokens 变成词；出现非 Word 就是错误。
func words(tokens []Token) ([]string, error) {
	out := make([]string, 0, len(tokens))
	for _, token := range tokens {
		if token.Kind != Word {
			return nil, errors.New("redirect needs a stdout command")
		}
		out = append(out, token.Text)
	}
	return out, nil
}

func parseAction(tokens []Token) (*step, error) {
	args, err := words(tokens)
	if err != nil {
		return nil, err
	}
	if len(args) == 0 {
		return nil, errors.New("unknown intercepted command")
	}
	verb, rest := args[0], args[1:]
	switch verb {
	case "echo":
		return parseEcho(rest)
	case "cat":
		return parseCat(rest)
	case "ls":
		return parseLs(rest)
	case "grep":
		return parseGrep(rest)
	case "head":
		return parseHeadTail(rest, false)
	case "tail":
		return parseHeadTail(rest, true)
	case "wc":
		return parseWc(rest)
	case "find":
		return parseFind(rest)
	case "diff":
		return parseDiff(rest)
	case "pwd":
		return parsePwd(rest)
	case "touch", "rm", "rmdir":
		return parseOnePath(verb, rest)
	case "mkdir":
		return parseMkdir(rest)
	case "cp", "mv":
		return parseTwoPaths(verb, rest)
	case "sed":
		return parseSedStep(rest)
	case "cd":
		return parseCd(rest)
	}
	return nil, fmt.Errorf("unknown intercepted command: %s", verb)
}

func oneArg(args []string, message string) (string, error) {
	if len(args) != 1 || args[0] == "" {
		return "", errors.New(message)
	}
	return args[0], nil
}

func twoArgs(args []string, message string) (string, string, error) {
	if len(args) != 2 || args[0] == "" || args[1] == "" {
		return "", "", errors.New(message)
	}
	return args[0], args[1], nil
}

func parseEcho(args []string) (*step, error) {
	newline := true
	if len(args) > 0 && args[0] == "-n" {
		args = args[1:]
		newline = false
	}
	text := unescapeEcho(strings.Join(args, " "))
	if newline {
		text += "\n"
	}
	return &step{kind: stepEcho, text: []byte(text)}, nil
}

// unescapeEcho 只认 \n \t \\，其余反斜杠原样保留（与 v1 一致）。
func unescapeEcho(text string) string {
	var b strings.Builder
	for index := 0; index < len(text); index++ {
		if text[index] != '\\' || index+1 >= len(text) {
			b.WriteByte(text[index])
			continue
		}
		index++
		switch text[index] {
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		case '\\':
			b.WriteByte('\\')
		default:
			b.WriteByte('\\')
			b.WriteByte(text[index])
		}
	}
	return b.String()
}

func parseCat(args []string) (*step, error) {
	if len(args) == 0 {
		return nil, errors.New("cat needs at least one path")
	}
	return &step{kind: stepCat, paths: args}, nil
}

func parseLs(args []string) (*step, error) {
	var path string
	seenPath := false
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") && len(arg) > 1 {
			if arg == "-a" {
				continue // 点开头的路径本来就不在世界里，-a 是空操作。
			}
			if strings.Contains(arg, "l") {
				return nil, errors.New("ls -l is not representable: the world is (path, bytes)")
			}
			return nil, errors.New("ls supports only -a")
		}
		if seenPath {
			return nil, errors.New("ls takes at most one path")
		}
		path, seenPath = arg, true
	}
	return &step{kind: stepLs, path: path}, nil
}

func parseGrep(args []string) (*step, error) {
	var opts grepOpts
	index := 0
	for ; index < len(args); index++ {
		arg := args[index]
		if len(arg) < 2 || arg[0] != '-' {
			break
		}
		for _, flag := range arg[1:] {
			switch flag {
			case 'n':
				opts.lineNumbers = true
			case 'i':
				opts.ignoreCase = true
			case 'v':
				opts.invert = true
			case 'r', 'R':
			default:
				return nil, errors.New("grep supports only -n/-i/-v/-r")
			}
		}
	}
	positional := args[index:]
	if len(positional) == 0 || len(positional) > 2 || positional[0] == "" {
		return nil, errors.New("grep needs PATTERN [GLOB]")
	}
	parsed := &step{kind: stepGrep, needle: positional[0], grep: opts}
	if len(positional) == 2 {
		if positional[1] == "" {
			return nil, errors.New("grep needs PATTERN [GLOB]")
		}
		parsed.glob = positional[1]
	}
	return parsed, nil
}

func parseHeadTail(args []string, tail bool) (*step, error) {
	name := "head"
	if tail {
		name = "tail"
	}
	count := uint64(10)
	var path string
	seenPath := false
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if strings.HasPrefix(arg, "-") && arg != "-" {
			value := arg[1:]
			if value == "n" {
				index++
				if index >= len(args) {
					return nil, fmt.Errorf("%s -n needs a number", name)
				}
				value = args[index]
			}
			number, err := strconv.ParseUint(value, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("%s -n must be a number", name)
			}
			count = number
			continue
		}
		if seenPath {
			return nil, fmt.Errorf("%s needs one path", name)
		}
		path, seenPath = arg, true
	}
	if !seenPath || path == "" {
		return nil, fmt.Errorf("%s needs one path", name)
	}
	return &step{kind: stepHead, path: path, lines: count, tail: tail}, nil
}

func parseWc(args []string) (*step, error) {
	mode := wcAll
	var path string
	seenPath := false
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") && len(arg) > 1 {
			switch arg {
			case "-l":
				mode = wcLines
			case "-w":
				mode = wcWords
			case "-c":
				mode = wcBytes
			default:
				return nil, errors.New("wc supports only -l/-w/-c")
			}
			continue
		}
		if seenPath {
			return nil, errors.New("wc needs one path")
		}
		path, seenPath = arg, true
	}
	if !seenPath || path == "" {
		return nil, errors.New("wc needs one path")
	}
	return &step{kind: stepWc, path: path, wc: mode}, nil
}

func parseFind(args []string) (*step, error) {
	parsed := &step{kind: stepFind}
	dirSeen := false
	globSeen := false
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "-name":
			if !dirSeen {
				return nil, errors.New("find needs DIR before -name (paths precede expression)")
			}
			if globSeen {
				return nil, errors.New("find -name given twice")
			}
			index++
			if index >= len(args) || args[index] == "" {
				return nil, errors.New("find -name needs a glob")
			}
			parsed.glob = args[index]
			globSeen = true
		case strings.HasPrefix(arg, "-") && arg != "-":
			return nil, errors.New("find supports only -name GLOB")
		default:
			if dirSeen || globSeen {
				return nil, errors.New("find takes one path")
			}
			parsed.path = arg
			dirSeen = true
		}
	}
	return parsed, nil
}

func parseDiff(args []string) (*step, error) {
	src, dst, err := twoArgs(args, "diff needs src dst")
	if err != nil {
		return nil, err
	}
	return &step{kind: stepDiff, src: src, dst: dst}, nil
}

func parsePwd(args []string) (*step, error) {
	if len(args) > 0 {
		return nil, errors.New("pwd takes no arguments")
	}
	return &step{kind: stepPwd}, nil
}

func parseOnePath(verb string, args []string) (*step, error) {
	path, err := oneArg(args, verb+" needs one path")
	if err != nil {
		return nil, err
	}
	kind := stepRm
	switch verb {
	case "touch":
		kind = stepTouch
	case "rmdir":
		kind = stepRmdir
	}
	return &step{kind: kind, path: path}, nil
}

// parseCd 解析 cd。没有参数是回根；`/` 也是回根；只认一个词。
func parseCd(args []string) (*step, error) {
	if len(args) == 0 {
		return &step{kind: stepCd}, nil
	}
	path, err := oneArg(args, "cd takes at most one directory")
	if err != nil {
		return nil, err
	}
	return &step{kind: stepCd, path: path}, nil
}

func parseMkdir(args []string) (*step, error) {
	parents := false
	if len(args) == 2 && args[0] == "-p" {
		parents = true
		args = args[1:]
	}
	path, err := oneArg(args, "mkdir needs one path")
	if err != nil {
		return nil, err
	}
	return &step{kind: stepMkdir, path: path, parents: parents}, nil
}

func parseTwoPaths(verb string, args []string) (*step, error) {
	src, dst, err := twoArgs(args, verb+" needs src dst")
	if err != nil {
		return nil, err
	}
	kind := stepCp
	if verb == "mv" {
		kind = stepMv
	}
	return &step{kind: kind, src: src, dst: dst}, nil
}

func parseSedStep(args []string) (*step, error) {
	if len(args) == 0 || !strings.HasPrefix(args[0], "-i") {
		return nil, errors.New("sed needs -i")
	}
	flag := args[0]
	rest := args[1:]

	var scripts []string
	if inline := strings.TrimSpace(flag[2:]); inline != "" {
		scripts = append(scripts, splitScripts(inline)...)
	}

	if len(rest) == 0 {
		return nil, errors.New("sed -i needs SCRIPT FILE")
	}
	file := rest[len(rest)-1]
	if file == "" {
		return nil, errors.New("sed -i needs SCRIPT FILE")
	}
	body := rest[:len(rest)-1]

	var loose []string
	flush := func() {
		if len(loose) == 0 {
			return
		}
		scripts = append(scripts, splitScripts(strings.Join(loose, " "))...)
		loose = nil
	}
	for index := 0; index < len(body); index++ {
		arg := body[index]
		if arg == "-e" {
			index++
			if index >= len(body) {
				return nil, errors.New("sed -e needs a script")
			}
			flush()
			scripts = append(scripts, splitScripts(body[index])...)
			continue
		}
		loose = append(loose, arg)
	}
	flush()
	if len(scripts) == 0 {
		return nil, errors.New("sed -i needs SCRIPT FILE")
	}
	return &step{kind: stepSed, path: file, scripts: scripts}, nil
}
