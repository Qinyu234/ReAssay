// Command msglog 看历史：列出各段会话，或者看某一段的全文。
//
//	msglog            列出所有会话
//	msglog s3         看 s3 的全文
//
// msg 只负责追加，看是另一个命令——两件事不该共用一个入口。
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"reassay/store"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "用法: msglog [会话名]")
		flag.PrintDefaults()
	}
	flag.Parse()

	sessions, err := store.List()
	if err != nil {
		fail(err.Error())
	}
	if len(sessions) == 0 {
		fmt.Fprintln(os.Stderr, "还没有任何记录："+store.Home()+"/sessions")
		return
	}

	if flag.NArg() == 1 {
		session, err := store.Load(flag.Arg(0))
		if err != nil {
			fail(err.Error())
		}
		show(session)
		return
	}
	if flag.NArg() > 1 {
		fail("最多给一个会话名")
	}
	list(sessions)
}

func list(sessions []*store.Session) {
	sums := make([]store.Summary, 0, len(sessions))
	for _, session := range sessions {
		sums = append(sums, store.Summarize(session))
	}
	fmt.Printf("%-8s %-34s %-22s %5s %8s %8s %7s %8s %8s\n",
		"会话", "provider/model", "工程", "轮数", "输入", "命中", "输出", "TTFT", "总耗时")
	var totalIn, totalCached, totalOut, turns int
	for _, s := range sums {
		fmt.Printf("%-8s %-34s %-22s %5d %8d %8d %7d %8s %8s\n",
			s.Session, s.Provider+"/"+s.Model, workspaceLabel(s.Cwd), s.Turns,
			s.Input, s.Cached, s.Output,
			dur(s.AvgTTFT()), dur(s.AvgMs()))
		totalIn += s.Input
		totalCached += s.Cached
		totalOut += s.Output
		turns += s.Turns
	}
	fmt.Printf("\n%d 段会话，%d 轮，输入 %d（命中 %d，%.0f%%），输出 %d\n",
		len(sums), turns, totalIn, totalCached, pct(totalCached, totalIn), totalOut)
}

func show(session *store.Session) {
	evs := session.Events

	var turns int
	var in, cached, out int
	var ttft, ms int
	for _, ev := range evs {
		if ev.Role == "assistant" {
			turns++
			in += ev.Input
			cached += ev.Cached
			out += ev.Output
			ttft += ev.TTFTMs
			ms += ev.Ms
		}
	}
	fmt.Printf("[%s] %s/%s\n", session.ID(), session.Header.Provider, session.Header.Model)
	fmt.Printf("工程 %s\n", session.Header.Cwd)
	fmt.Printf("%d 轮 | 输入 %d（命中 %d）输出 %d | %s → %s\n\n",
		turns, in, cached, out,
		time.UnixMilli(session.Header.CreatedAt).Local().Format("01-02 15:04"),
		time.UnixMilli(evs[len(evs)-1].Time).Local().Format("15:04"))

	for i, ev := range evs {
		switch {
		case ev.Role == "assistant" && len(ev.ToolCalls) > 0:
			// 要调工具的那一轮：正文通常是空的，重点是它想调什么。
			if ev.Content != "" {
				fmt.Printf("assistant: %s\n", ev.Content)
			}
			for _, tc := range ev.ToolCalls {
				fmt.Printf("   ⟩ %s %s\n", tc.Name, tc.Arguments)
			}
		case ev.Role == "tool":
			fmt.Printf("tool(%s): %s\n", ev.ToolCallID, indentTail(ev.Content))
			// 真正的改动在 FS 链里，这里只标出落在哪条、动了什么。
			if ev.FsSeq > 0 {
				fmt.Printf("   改世界：链 #%d", ev.FsSeq)
				if len(ev.FsChanged) > 0 {
					fmt.Printf(" · %s", strings.Join(ev.FsChanged, " "))
				}
				fmt.Println()
			}
		default:
			fmt.Printf("%s: %s\n", ev.Role, ev.Content)
		}
		// 每轮回答后面跟一条该轮的测量值，不然只有汇总看不出哪一轮慢。
		// 要调工具的那一条不是「一轮的结束」，没有独立用量，别印一行 0。
		if ev.Role == "assistant" && len(ev.ToolCalls) == 0 {
			write := ""
			if ev.CacheWrite > 0 {
				write = fmt.Sprintf("，写缓存 %d", ev.CacheWrite)
			}
			fmt.Printf("   ↳ TTFT %s | 总 %s | 输入 %d（命中 %d%s）输出 %d\n",
				dur(time.Duration(ev.TTFTMs)*time.Millisecond), dur(time.Duration(ev.Ms)*time.Millisecond),
				ev.Input, ev.Cached, write, ev.Output)
		}
		if i < len(evs)-1 {
			fmt.Println()
		}
	}
}

// indentTail 把工具输出折成一行：多行输出会让历史难读。
func indentTail(s string) string {
	s = strings.TrimRight(s, "\n")
	lines := strings.Split(s, "\n")
	if len(lines) <= 3 {
		return s
	}
	return strings.Join(lines[:3], "\n    ") + fmt.Sprintf("\n    …（共 %d 行）", len(lines))
}

// workspaceLabel 只显示工程目录的最后一段：表格放不下完整路径。
func workspaceLabel(path string) string {
	if path == "" {
		return "—"
	}
	path = strings.TrimRight(path, `\/`)
	if i := strings.LastIndexAny(path, `\/`); i >= 0 {
		return path[i+1:]
	}
	return path
}

// dur 把时长印成人看的。0 表示没测到，印成 — 而不是 0s。
func dur(d time.Duration) string {
	if d <= 0 {
		return "—"
	}
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	return fmt.Sprintf("%.2fs", d.Seconds())
}

func pct(part, whole int) float64 {
	if whole == 0 {
		return 0
	}
	return float64(part) / float64(whole) * 100
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, "msglog: "+msg)
	os.Exit(1)
}

var _ = strings.TrimSpace
