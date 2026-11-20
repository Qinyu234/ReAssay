// Command msglog 看历史：列出各段会话，或者看某一段的全文。
//
//	msglog            列出所有会话
//	msglog s3         看 s3 的全文
//
// msg 只负责追加，看是另一个命令——两件事不该共用一个入口。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"reassay/store"
)

func main() {
	db := flag.String("db", "", "库文件路径；默认读 REASSAY_DB，再没有就用 ~/.reassay/reassay.db")
	export := flag.String("export", "", "把这个会话按 JSONL 打到 stdout")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "用法: msglog [-db 文件路径] [会话名]")
		fmt.Fprintln(os.Stderr, "      msglog [-db 文件路径] -export 会话名")
		flag.PrintDefaults()
	}
	flag.Parse()

	dbStore, err := store.Open(firstNonEmpty(*db, os.Getenv("REASSAY_DB")))
	if err != nil {
		fail(err.Error())
	}
	defer dbStore.Close()

	if *export != "" {
		if flag.NArg() > 0 {
			fail("-export 用会话名作参数，不要再给位置参数")
		}
		session, err := dbStore.Load(*export)
		if err != nil {
			fail(err.Error())
		}
		if err := writeJSONL(os.Stdout, session); err != nil {
			fail(err.Error())
		}
		return
	}

	sessions, err := dbStore.List()
	if err != nil {
		fail(err.Error())
	}
	if len(sessions) == 0 {
		fmt.Fprintln(os.Stderr, "还没有任何记录")
		return
	}

	if flag.NArg() == 1 {
		session, err := dbStore.Load(flag.Arg(0))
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

// writeJSONL 把会话导出成 JSONL：第一行头，后面一行一个事件。
func writeJSONL(w io.Writer, session *store.Session) error {
	enc := json.NewEncoder(w)
	if err := enc.Encode(session.Header); err != nil {
		return err
	}
	for _, ev := range session.Events {
		if err := enc.Encode(ev); err != nil {
			return err
		}
	}
	return nil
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
	fmt.Printf("\n%d 段会话，%d 轮，输入 %d 未命中 + %d 命中（命中率 %.0f%%），输出 %d\n",
		len(sums), turns, totalIn, totalCached, pct(totalCached, totalIn+totalCached), totalOut)
}

func show(session *store.Session) {
	evs := session.Events
	summary := store.Summarize(session)
	fmt.Printf("[%s] %s/%s\n", session.ID(), session.Header.Provider, session.Header.Model)
	fmt.Printf("工程 %s\n", session.Header.Cwd)
	fmt.Printf("%d 轮 | 输入 %d 未命中 + %d 命中 | 输出 %d | %s → %s\n\n",
		summary.Turns, summary.Input, summary.Cached, summary.Output,
		time.UnixMilli(session.Header.CreatedAt).Local().Format("01-02 15:04"),
		summary.Last.Local().Format("15:04"))

	for i, ev := range evs {
		// 方向：→ 是我发出去的，← 是从厂商听来的。
		arrow := "→"
		if ev.Dir == "in" {
			arrow = "←"
		}
		switch text, ok := aside(ev, arrow); {
		case ok:
			fmt.Print(text)
		case ev.Role == "assistant" && len(ev.ToolCalls) > 0:
			// 要调工具的那一轮：正文通常是空的，重点是它想调什么。
			if ev.Content != "" {
				fmt.Printf("%s assistant: %s\n", arrow, ev.Content)
			}
			for _, tc := range ev.ToolCalls {
				fmt.Printf("   ⟩ %s %s\n", tc.Name, tc.Arguments)
			}
		case ev.Role == "tool":
			fmt.Printf("%s tool(%s): %s\n", arrow, ev.ToolCallID, indentTail(ev.Content))
			// 真正的改动在 FS 链里，这里只标出拆成了哪几段、落在哪几条。
			if note := fsNote(ev); note != "" {
				fmt.Printf("   fs: %s\n", note)
			}
		default:
			fmt.Printf("%s %s: %s\n", arrow, ev.Role, ev.Content)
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

// aside 渲染会话旁注：todo 与 notice。不是旁注就返回 false。
func aside(ev store.Event, arrow string) (string, bool) {
	switch ev.Type {
	case "todo":
		return arrow + " todo:\n" + indent(store.RenderTodo(ev.Items), "  "), true
	case "notice":
		return arrow + " notice: " + ev.Content + "\n", true
	}
	return "", false
}

// indent 给整块文本的每一行加前缀，空行不动。
func indent(text, prefix string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	for index, line := range lines {
		if line != "" {
			lines[index] = prefix + line
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

// fsNote 是一次工具调用在 FS 那边的对应关系：分组、每段落在链的哪一条、动过什么。
func fsNote(ev store.Event) string {
	var parts []string
	if ev.FsGroup != "" {
		parts = append(parts, "组 "+ev.FsGroup)
	}
	if len(ev.FsAtoms) > 0 {
		atoms := make([]string, 0, len(ev.FsAtoms))
		for _, atom := range ev.FsAtoms {
			switch {
			case atom.Skipped:
				atoms = append(atoms, fmt.Sprintf("%d·跳过", atom.Stage))
			case atom.Seq > 0:
				atoms = append(atoms, fmt.Sprintf("%d→#%d", atom.Stage, atom.Seq))
			default:
				atoms = append(atoms, fmt.Sprintf("%d·只读", atom.Stage))
			}
		}
		parts = append(parts, strings.Join(atoms, " "))
	}
	if len(ev.FsChanged) > 0 {
		parts = append(parts, strings.Join(unique(ev.FsChanged), " "))
	}
	return strings.Join(parts, " · ")
}

// unique 去重、保持顺序：同一条命令反复写同一个文件时会重复列出。
func unique(items []string) []string {
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		if seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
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

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
