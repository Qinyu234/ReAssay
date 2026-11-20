package bash

// Shell 是被拦截的 bash：一行一行地解析，一行一行地执行，每执行一步就把
// 它的指令对写进链。
//
// 整段脚本先全部解析再执行：有一行认不出就一条都不跑（v1 的 F08）。这样
// 「脚本跑到一半才发现第 3 行不认识」不会留下改了却没人知道的世界。

import (
	"context"
	"strings"

	"reassay/world"
)

// Shell 把一个世界和一条链绑在一起。
type Shell struct {
	World *world.World
	Chain *world.Chain // 可以为 nil：不记录，只执行

	// LastSeq / LastChanged 是最近一次 Run 写进链的最后一条记录的序号与路径。
	// 会话日志只存这个指针：真正的内容在链里。
	LastSeq     int64
	LastChanged []string
}

type parsedStep struct {
	line string
	step *step
	// external 非空表示这一行交给外部程序（白名单里的 cargo/go/git…）。
	external []string
}

// ParseScript 解析整段脚本。空行与 # 开头的行跳过。
func ParseScript(script string) ([]parsedStep, error) {
	var out []parsedStep
	for _, raw := range strings.Split(script, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		tokens, err := Split(line)
		if err != nil {
			return nil, &ScriptError{Line: line, Reason: err.Error()}
		}
		if args, ok := externalArgs(tokens); ok {
			out = append(out, parsedStep{line: line, external: args})
			continue
		}
		parsed, err := parseTokens(tokens)
		if err != nil {
			return nil, &ScriptError{Line: line, Reason: err.Error()}
		}
		out = append(out, parsedStep{line: line, step: parsed})
	}
	return out, nil
}

// ScriptError 是一行认不出时的错误：带上那一行，模型才知道该改哪。
type ScriptError struct {
	Line   string
	Reason string
}

func (e *ScriptError) Error() string {
	return e.Line + ": " + e.Reason
}

// Run 执行整段脚本，返回给模型的输出与退出码。写过的步骤已经入链。
//
// exitCode 只由外部程序给出；被拦截的命令要么成功（0），要么返回 error。
func (s *Shell) Run(ctx context.Context, script string) (string, int, error) {
	s.LastSeq, s.LastChanged = 0, nil
	steps, err := ParseScript(script)
	if err != nil {
		return "", 1, err
	}
	var out strings.Builder
	for _, parsed := range steps {
		if err := ctx.Err(); err != nil {
			return out.String(), 1, err
		}
		if parsed.external != nil {
			text, code, err := s.runExternal(ctx, parsed.line, parsed.external)
			out.WriteString(text)
			if err != nil || code != 0 {
				return out.String(), code, err
			}
			continue
		}
		text, pairs, err := exec(s.World, parsed.step)
		if err != nil {
			return out.String(), 1, err
		}
		out.WriteString(text)
		if len(pairs) > 0 && s.Chain != nil {
			record, err := s.Chain.Append(parsed.line, pairs)
			if err != nil {
				return out.String(), 1, err
			}
			s.noteRecord(record)
		}
	}
	return out.String(), 0, nil
}

// noteRecord 记下这条记录，好让会话日志引用它。
func (s *Shell) noteRecord(record world.Record) {
	s.LastSeq = record.Seq
	s.LastChanged = append(s.LastChanged, record.Paths()...)
}

