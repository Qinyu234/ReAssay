package bash

// 管道：左边必须是有 stdout 的读动词，中间几段是内存里的过滤器，右边可以是
// 过滤器，也可以是 tee（还没实现）。
//
// 过滤器只认 stdin 形式：`grep PAT f` 是普通 step，不是过滤器。

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// parsePipeline 解析一条管道。
func parsePipeline(tokens []Token) (*step, error) {
	var segments [][]Token
	start := 0
	for index, token := range tokens {
		if token.Kind != Pipe {
			continue
		}
		segments = append(segments, tokens[start:index])
		start = index + 1
	}
	segments = append(segments, tokens[start:])

	for _, segment := range segments {
		if len(segment) == 0 {
			return nil, errors.New("pipe needs a command on both sides")
		}
		for _, token := range segment {
			if token.Kind == Redirect || token.Kind == RedirectAppend {
				return nil, errors.New("redirect inside a pipe stage")
			}
		}
	}

	source, err := parseAction(segments[0])
	if err != nil {
		return nil, err
	}
	if !isStdoutStep(source.kind) {
		return nil, errors.New("pipe needs a stdout command on the left")
	}

	parsed := &step{kind: stepPipe, inner: source}
	for index, segment := range segments[1:] {
		args, err := words(segment)
		if err != nil {
			return nil, err
		}
		filter, err := parseFilter(args)
		if err != nil {
			return nil, err
		}
		_ = index
		parsed.stages = append(parsed.stages, filter)
	}
	return parsed, nil
}

// isStdoutStep 是「能当管道左端」的白名单。
func isStdoutStep(kind stepKind) bool {
	switch kind {
	case stepEcho, stepCat, stepHead, stepWc, stepGrep, stepDiff, stepFind:
		return true
	}
	return false
}

// parseFilter 解析一段只读 stdin 的过滤器。
func parseFilter(args []string) (stage, error) {
	if len(args) == 0 {
		return stage{}, errors.New("empty pipe stage")
	}
	switch args[0] {
	case "cat":
		if len(args) > 1 {
			return stage{}, errors.New("pipe stage cat takes no path")
		}
		return stage{verb: "cat"}, nil
	case "grep":
		return parseGrepFilter(args[1:])
	case "sort":
		return parseSortFilter(args[1:])
	case "uniq":
		return parseUniqFilter(args[1:])
	case "cut":
		return parseCutFilter(args[1:])
	case "head", "tail":
		return parseHeadTailFilter(args[0], args[1:])
	case "wc":
		return parseWcFilter(args[1:])
	case "tee":
		return stage{}, errors.New("tee is not implemented yet; write the stage output with a redirect instead")
	}
	return stage{}, errors.New("pipe stage must read stdin: cat/grep/sort/uniq/cut/head/tail/wc/tee")
}

func parseGrepFilter(args []string) (stage, error) {
	filter := stage{verb: "grep"}
	index := 0
	for ; index < len(args); index++ {
		arg := args[index]
		if len(arg) < 2 || arg[0] != '-' {
			break
		}
		for _, flag := range arg[1:] {
			switch flag {
			case 'n':
				filter.grep.lineNumbers = true
			case 'i':
				filter.grep.ignoreCase = true
			case 'v':
				filter.grep.invert = true
			default:
				return stage{}, errors.New("grep flag not supported in a pipe")
			}
		}
	}
	if len(args)-index != 1 {
		return stage{}, errors.New("pipe stage grep takes one pattern")
	}
	if args[index] == "" {
		return stage{}, errors.New("grep needs a pattern")
	}
	filter.needle = args[index]
	return filter, nil
}

func parseSortFilter(args []string) (stage, error) {
	filter := stage{verb: "sort"}
	for _, arg := range args {
		switch arg {
		case "-n":
			filter.ordered = true
		case "-r":
			filter.reverse = true
		default:
			return stage{}, fmt.Errorf("sort flag not supported: %s", arg)
		}
	}
	return filter, nil
}

func parseUniqFilter(args []string) (stage, error) {
	filter := stage{verb: "uniq"}
	for _, arg := range args {
		switch arg {
		case "-c":
			filter.counted = true
		default:
			return stage{}, fmt.Errorf("uniq flag not supported: %s", arg)
		}
	}
	return filter, nil
}

func parseCutFilter(args []string) (stage, error) {
	filter := stage{verb: "cut"}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch arg {
		case "-d":
			index++
			if index >= len(args) {
				return stage{}, errors.New("cut -d needs a delimiter")
			}
			if len([]rune(args[index])) != 1 {
				return stage{}, errors.New("cut -d takes a single character")
			}
			filter.delim = args[index]
		case "-f":
			index++
			if index >= len(args) {
				return stage{}, errors.New("cut -f needs a field list")
			}
			fields, err := parseFields(args[index])
			if err != nil {
				return stage{}, err
			}
			filter.fields = fields
		default:
			return stage{}, fmt.Errorf("cut flag not supported: %s", arg)
		}
	}
	if len(filter.fields) == 0 {
		return stage{}, errors.New("cut needs -f")
	}
	return filter, nil
}

func parseFields(list string) ([]int, error) {
	var fields []int
	for _, part := range strings.Split(list, ",") {
		number, err := strconv.Atoi(part)
		if err != nil {
			return nil, errors.New("cut -f takes comma-separated numbers")
		}
		if number < 1 {
			return nil, errors.New("cut fields are 1-based")
		}
		fields = append(fields, number)
	}
	return fields, nil
}

func parseHeadTailFilter(verb string, args []string) (stage, error) {
	filter := stage{verb: verb, count: 10, tail: verb == "tail"}
	switch {
	case len(args) == 0:
		return filter, nil
	case len(args) == 2 && args[0] == "-n":
		number, err := strconv.ParseUint(args[1], 10, 64)
		if err != nil {
			return stage{}, fmt.Errorf("%s needs a line count", verb)
		}
		filter.count = number
		return filter, nil
	}
	return stage{}, fmt.Errorf("%s takes -n N", verb)
}

func parseWcFilter(args []string) (stage, error) {
	filter := stage{verb: "wc", wc: wcAll}
	switch {
	case len(args) == 0:
		return filter, nil
	case len(args) == 1:
		switch args[0] {
		case "-l":
			filter.wc = wcLines
		case "-w":
			filter.wc = wcWords
		case "-c":
			filter.wc = wcBytes
		default:
			return stage{}, errors.New("wc takes -l, -w or -c")
		}
		return filter, nil
	}
	return stage{}, errors.New("wc takes -l, -w or -c")
}
