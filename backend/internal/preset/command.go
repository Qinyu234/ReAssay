package preset

import (
	"fmt"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

var allowedCommands = map[string]bool{
	"fs_ls": true,
}

func LowerCommand(command string) ([]SimpleCommand, error) {
	if strings.TrimSpace(command) == "" || strings.Contains(command, "\x00") {
		return nil, fmt.Errorf("%w: empty command", ErrInvalidCall)
	}
	parser := syntax.NewParser(syntax.Variant(syntax.LangBash))
	file, err := parser.Parse(strings.NewReader(command), "")
	if err != nil {
		return nil, fmt.Errorf("%w: command syntax: %w", ErrInvalidCall, err)
	}
	if len(file.Stmts) == 0 {
		return nil, fmt.Errorf("%w: empty command", ErrInvalidCall)
	}
	out := make([]SimpleCommand, 0, len(file.Stmts))
	for _, stmt := range file.Stmts {
		if stmt == nil || stmt.Cmd == nil || stmt.Negated || stmt.Background || stmt.Coprocess || len(stmt.Redirs) != 0 {
			return nil, fmt.Errorf("%w: forbidden command construct", ErrInvalidCall)
		}
		call, ok := stmt.Cmd.(*syntax.CallExpr)
		if !ok {
			return nil, fmt.Errorf("%w: only simple commands are allowed", ErrInvalidCall)
		}
		if len(call.Assigns) != 0 || len(call.Args) == 0 {
			return nil, fmt.Errorf("%w: assignments and empty commands are forbidden", ErrInvalidCall)
		}
		name, err := literalWord(call.Args[0])
		if err != nil {
			return nil, err
		}
		if !allowedCommands[name] {
			return nil, fmt.Errorf("%w: command %q is not allowlisted", ErrInvalidCall, name)
		}
		args := make([]string, 0, len(call.Args)-1)
		for _, word := range call.Args[1:] {
			arg, err := literalWord(word)
			if err != nil {
				return nil, err
			}
			args = append(args, arg)
		}
		out = append(out, SimpleCommand{Name: name, Args: args})
	}
	return out, nil
}

type SimpleCommand struct {
	Name string   `json:"name"`
	Args []string `json:"args"`
}

func literalWord(word *syntax.Word) (string, error) {
	if word == nil || len(word.Parts) == 0 {
		return "", fmt.Errorf("%w: empty word", ErrInvalidCall)
	}
	var out strings.Builder
	for _, part := range word.Parts {
		switch value := part.(type) {
		case *syntax.Lit:

			if strings.ContainsAny(value.Value, "*?[") {
				return "", fmt.Errorf("%w: glob expansion is forbidden", ErrInvalidCall)
			}
			out.WriteString(value.Value)
		case *syntax.SglQuoted:
			if value.Dollar {
				return "", fmt.Errorf("%w: ANSI-C quoting is forbidden", ErrInvalidCall)
			}
			out.WriteString(value.Value)
		case *syntax.DblQuoted:
			if value.Dollar {
				return "", fmt.Errorf("%w: locale quoting is forbidden", ErrInvalidCall)
			}
			for _, nested := range value.Parts {
				lit, ok := nested.(*syntax.Lit)
				if !ok {
					return "", fmt.Errorf("%w: dynamic expansion in quotes is forbidden", ErrInvalidCall)
				}
				out.WriteString(lit.Value)
			}
		default:
			return "", fmt.Errorf("%w: dynamic or compound word %T is forbidden", ErrInvalidCall, part)
		}
	}
	return out.String(), nil
}
