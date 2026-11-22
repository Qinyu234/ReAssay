package bash

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"reassay/world"
)

type sedKind int

const (
	sedSubst sedKind = iota
	sedDelete
	sedChange
	sedAppend
	sedInsert
)

type sedOp struct {
	kind        sedKind
	from        uint64
	to          uint64
	addressed   bool
	pattern     string
	replacement string
	global      bool
	text        string
}

var (
	errSedAddress     = errors.New("sed address must be a line number")
	errSedBadLine     = errors.New("bad line number")
	errSedZeroLine    = errors.New("line 0 is not a line (lines are 1-based)")
	errSedRangeSecond = errors.New("range needs a second line number, e.g. 2,4d")
	errSedRangeBack   = errors.New("range must not run backwards")
	errSedUnsupported = errors.New("only d, c, a and i are supported after an address")
	errSedSep         = errors.New("s needs a separator, e.g. s/a/b/")
	errSedParts       = errors.New("s needs pattern and replacement")
	errSedFlag        = errors.New("only the g flag is supported")
)

func parseSed(script string) (sedOp, error) {
	script = strings.TrimSpace(script)
	if strings.HasPrefix(script, "s") {
		return parseSubstitution(script[1:])
	}

	digits := 0
	for digits < len(script) && script[digits] >= '0' && script[digits] <= '9' {
		digits++
	}
	if digits == 0 {
		return sedOp{}, errSedAddress
	}
	from, err := strconv.ParseUint(script[:digits], 10, 64)
	if err != nil {
		return sedOp{}, errSedBadLine
	}
	if from == 0 {
		return sedOp{}, errSedZeroLine
	}
	rest := script[digits:]
	to := from
	if strings.HasPrefix(rest, ",") {
		rest = rest[1:]
		end := 0
		for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
			end++
		}
		if end == 0 {
			return sedOp{}, errSedRangeSecond
		}
		to, err = strconv.ParseUint(rest[:end], 10, 64)
		if err != nil {
			return sedOp{}, errSedBadLine
		}
		if to < from {
			return sedOp{}, errSedRangeBack
		}
		rest = rest[end:]
	}
	if rest == "" {
		return sedOp{}, errSedUnsupported
	}
	command, text := rest[0], rest[1:]
	switch command {
	case 'd':
		return sedOp{kind: sedDelete, from: from, to: to}, nil
	case 'c':
		return sedOp{kind: sedChange, from: from, to: to, text: sedText(text)}, nil
	case 'a':
		return sedOp{kind: sedAppend, from: from, to: to, text: sedText(text)}, nil
	case 'i':
		return sedOp{kind: sedInsert, from: from, to: to, text: sedText(text)}, nil
	case 's':
		op, err := parseSubstitution(text)
		if err != nil {
			return sedOp{}, err
		}
		op.from, op.to, op.addressed = from, to, true
		return op, nil
	default:
		return sedOp{}, errSedUnsupported
	}
}

func parseSubstitution(rest string) (sedOp, error) {
	if rest == "" {
		return sedOp{}, errSedSep
	}
	sep, size := firstRune(rest)
	parts := strings.Split(rest[size:], sep)
	if len(parts) < 2 {
		return sedOp{}, errSedParts
	}
	flag := ""
	if len(parts) > 2 {
		flag = parts[2]
	}
	if flag != "" && flag != "g" {
		return sedOp{}, errSedFlag
	}
	return sedOp{
		kind:        sedSubst,
		pattern:     parts[0],
		replacement: parts[1],
		global:      flag == "g",
	}, nil
}

func sedText(text string) string {
	text = strings.TrimPrefix(text, `\`)
	return strings.TrimLeft(text, " \t")
}

func firstRune(text string) (string, int) {
	for _, r := range text {
		return string(r), len(string(r))
	}
	return "", 0
}

func sedCommands(doc world.Doc, path string, op sedOp) []world.Op {
	count := doc.Count()
	switch op.kind {
	case sedSubst:
		var ops []world.Op
		for index, line := range doc.Lines {
			lineNo := uint64(index) + 1
			if op.addressed && (lineNo < op.from || lineNo > op.to) {
				continue
			}
			var next string
			if op.global {
				next = strings.ReplaceAll(line, op.pattern, op.replacement)
			} else {
				next = strings.Replace(line, op.pattern, op.replacement, 1)
			}
			if next == line {
				continue
			}
			ops = append(ops, world.Op{
				Kind:    world.KindSedSubst,
				Path:    path,
				From:    lineNo,
				To:      lineNo,
				Content: []byte(next),
			})
		}
		return ops
	case sedDelete:
		if op.from > count {
			return nil
		}
		to := min(op.to, count)
		return []world.Op{{Kind: world.KindSedDelete, Path: path, From: op.from, To: to}}
	case sedChange:
		if op.from > count {
			return nil
		}
		to := min(op.to, count)
		return []world.Op{{
			Kind:    world.KindSedSubst,
			Path:    path,
			From:    op.from,
			To:      to,
			Content: []byte(op.text),
		}}
	case sedAppend:
		if op.from > count {
			return nil
		}
		return []world.Op{{
			Kind:    world.KindSedInsert,
			Path:    path,
			After:   op.from,
			Content: []byte(op.text),
		}}
	case sedInsert:
		if op.from > count {
			return nil
		}
		return []world.Op{{
			Kind:    world.KindSedInsert,
			Path:    path,
			After:   op.from - 1,
			Content: []byte(op.text),
		}}
	default:
		panic(fmt.Sprintf("unreachable sed kind %d", op.kind))
	}
}

func splitScripts(text string) []string {
	var scripts []string
	var buffer strings.Builder
	buffering := false
	for _, part := range strings.Split(text, ";") {
		part = strings.TrimSpace(part)
		if buffering {
			buffer.WriteString(";")
			buffer.WriteString(part)
			continue
		}
		if part == "" {
			continue
		}
		if isTextCommand(part) {
			buffering = true
			buffer.WriteString(part)
			continue
		}
		scripts = append(scripts, part)
	}
	if buffering {
		scripts = append(scripts, buffer.String())
	}
	return scripts
}

func isTextCommand(script string) bool {
	index := 0
	for index < len(script) && (script[index] >= '0' && script[index] <= '9' || script[index] == ',') {
		index++
	}
	return index < len(script) && strings.ContainsRune("cai", rune(script[index]))
}
