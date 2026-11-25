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
	db := flag.String("db", "", "database file path; defaults to REASSAY_DB, then ~/.reassay/reassay.db")
	export := flag.String("export", "", "dump this session as JSONL to stdout")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: msglog [-db file] [session]")
		fmt.Fprintln(os.Stderr, "       msglog [-db file] -export session")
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
			fail("-export takes the session name as its argument; do not pass positional arguments too")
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
		fmt.Fprintln(os.Stderr, "no records yet")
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
		fail("at most one session name may be given")
	}
	list(sessions)
}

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
		"session", "provider/model", "project", "turns", "input", "cached", "output", "TTFT", "total")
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
	fmt.Printf("\n%d sessions, %d turns, input %d uncached + %d cached (%.0f%% hit rate), output %d\n",
		len(sums), turns, totalIn, totalCached, pct(totalCached, totalIn+totalCached), totalOut)
}

func show(session *store.Session) {
	evs := session.Events
	summary := store.Summarize(session)
	fmt.Printf("[%s] %s/%s\n", session.ID(), session.Header.Provider, session.Header.Model)
	fmt.Printf("project %s\n", session.Header.Cwd)
	fmt.Printf("%d turns | input %d uncached + %d cached | output %d | %s → %s\n\n",
		summary.Turns, summary.Input, summary.Cached, summary.Output,
		time.UnixMilli(session.Header.CreatedAt).Local().Format("01-02 15:04"),
		summary.Last.Local().Format("15:04"))

	for i, ev := range evs {
		arrow := "→"
		if ev.Dir == "in" {
			arrow = "←"
		}
		switch text, ok := aside(ev, arrow); {
		case ok:
			fmt.Print(text)
		case ev.Role == "assistant" && len(ev.ToolCalls) > 0:
			if ev.Content != "" {
				fmt.Printf("%s assistant: %s\n", arrow, ev.Content)
			}
			for _, tc := range ev.ToolCalls {
				fmt.Printf("   ⟩ %s %s\n", tc.Name, tc.Arguments)
			}
		case ev.Role == "tool":
			fmt.Printf("%s tool(%s): %s\n", arrow, ev.ToolCallID, indentTail(ev.Content))
			if note := fsNote(ev); note != "" {
				fmt.Printf("   fs: %s\n", note)
			}
		default:
			fmt.Printf("%s %s: %s\n", arrow, ev.Role, ev.Content)
		}
		if ev.Role == "assistant" && len(ev.ToolCalls) == 0 {
			write := ""
			if ev.CacheWrite > 0 {
				write = fmt.Sprintf(", cache write %d", ev.CacheWrite)
			}
			fmt.Printf("   ↳ TTFT %s | total %s | input %d (cached %d%s) output %d\n",
				dur(time.Duration(ev.TTFTMs)*time.Millisecond), dur(time.Duration(ev.Ms)*time.Millisecond),
				ev.Input, ev.Cached, write, ev.Output)
		}
		if i < len(evs)-1 {
			fmt.Println()
		}
	}
}

func aside(ev store.Event, arrow string) (string, bool) {
	switch ev.Type {
	case "todo":
		return arrow + " todo:\n" + indent(store.RenderTodo(ev.Items), "  "), true
	case "notice":
		return arrow + " notice: " + ev.Content + "\n", true
	}
	return "", false
}

func indent(text, prefix string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	for index, line := range lines {
		if line != "" {
			lines[index] = prefix + line
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

func fsNote(ev store.Event) string {
	var parts []string
	if ev.FsGroup != "" {
		parts = append(parts, "group "+ev.FsGroup)
	}
	if len(ev.FsAtoms) > 0 {
		atoms := make([]string, 0, len(ev.FsAtoms))
		for _, atom := range ev.FsAtoms {
			switch {
			case atom.Skipped:
				atoms = append(atoms, fmt.Sprintf("%d·skipped", atom.Stage))
			case atom.Seq > 0:
				atoms = append(atoms, fmt.Sprintf("%d→#%d", atom.Stage, atom.Seq))
			default:
				atoms = append(atoms, fmt.Sprintf("%d·read-only", atom.Stage))
			}
		}
		parts = append(parts, strings.Join(atoms, " "))
	}
	if len(ev.FsChanged) > 0 {
		parts = append(parts, strings.Join(unique(ev.FsChanged), " "))
	}
	return strings.Join(parts, " · ")
}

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

func indentTail(s string) string {
	s = strings.TrimRight(s, "\n")
	lines := strings.Split(s, "\n")
	if len(lines) <= 3 {
		return s
	}
	return strings.Join(lines[:3], "\n    ") + fmt.Sprintf("\n    ... (%d lines total)", len(lines))
}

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
