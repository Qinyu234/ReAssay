// seed 造一个演示世界与会话库，全部走 filesystem / world / store 的真路径。
//
// 它不是产品功能：界面和界面检查器要真数据，而真数据得由真代码产生——所以
// 这里跑真命令、记真链、写真会话，前端里一行业务假数据都不许有。可重复执行：
// 先清空 -root 目录，再删 -db。
//
// 从 go/ 目录跑，默认落在仓库的 .tmp/（已被 .gitignore 忽略）：
//
//	go run ./cmd/seed
//	go run ./cmd/seed -root ../.tmp/demo -db ../.tmp/demo.db
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"reassay/bash"
	"reassay/filesystem"
	"reassay/hlc"
	"reassay/store"
	"reassay/world"
)

func main() {
	root := flag.String("root", "../.tmp/demo", "演示世界根目录（会被清空）")
	db := flag.String("db", "../.tmp/demo.db", "会话库文件（会被重建）")
	flag.Parse()
	if err := run(*root, *db); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run(rootFlag, dbFlag string) error {
	root, err := filepath.Abs(rootFlag)
	if err != nil {
		return err
	}
	if err := resetDir(root); err != nil {
		return err
	}
	db, err := filepath.Abs(dbFlag)
	if err != nil {
		return err
	}
	for _, name := range []string{db, db + "-wal", db + "-shm"} {
		if err := os.Remove(name); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(db), 0o755); err != nil {
		return err
	}

	w, err := world.Open(root)
	if err != nil {
		return err
	}
	chain, err := world.OpenChain(w.State())
	if err != nil {
		return err
	}
	manager, err := filesystem.New(w, chain, bash.Mount{Owner: "demo", Project: "app"})
	if err != nil {
		return err
	}
	if clock, clockErr := hlc.Open(w.State()); clockErr == nil {
		manager.Clock = clock
	}

	const (
		callRewrite  = "call_rewrite_main"
		callCompound = "call_compound"
		callRm       = "call_rm_draft"
	)

	mainV1 := `package main

import "fmt"

func main() {
	fmt.Println("reassay demo")
}
`
	mainV2 := `package main

import (
	"fmt"
	"os"
)

// main 是演示入口：打印工作目录与一条提示。
func main() {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("reassay demo v2")
	fmt.Println("cwd:", cwd)
}
`
	readme := `# ReAssay demo

由 ` + "`go run ./cmd/seed`" + ` 生成的演示世界。链、会话、文件都是真的。

## 目录

- src/main.go
- src/util.go
- notes/todo.md
`
	todo := `# TODO

- [x] 建演示世界
- [ ] 接 hostserver 截图
`
	util := `package main

// greeting 是 util.go 里唯一的函数。
func greeting(name string) string {
	return "hello, " + name
}
`
	draft := "这份草稿会被 rm 掉，逆元在链上。\n"

	write := func(path, content, call string) (filesystem.Reply, error) {
		reply := manager.Write(path, content, call)
		if reply.Err != nil {
			return reply, fmt.Errorf("write %s: %w", path, reply.Err)
		}
		return reply, nil
	}
	runCmd := func(script, call string) (filesystem.Reply, error) {
		reply := manager.Run(context.Background(), script, call)
		if reply.Err != nil {
			return reply, fmt.Errorf("run %q: %w", script, reply.Err)
		}
		return reply, nil
	}

	if _, err := write("src/main.go", mainV1, ""); err != nil {
		return err
	}
	if _, err := write("README.md", readme, ""); err != nil {
		return err
	}
	if _, err := write("notes/todo.md", todo, ""); err != nil {
		return err
	}
	if _, err := write("src/util.go", util, ""); err != nil {
		return err
	}
	if _, err := write("notes/draft.md", draft, ""); err != nil {
		return err
	}

	// rm：正元是 fs.rm，逆元是带摘要的 fs.rm_undo。
	rmReply, err := runCmd("rm notes/draft.md", callRm)
	if err != nil {
		return err
	}

	// 多原子复合命令：&& 拆成三个原子，共享一个 group。
	if _, err := runCmd(
		"mkdir -p assets && echo 'demo' > assets/mode.txt && echo '- [ ] 补 README 的第二段' >> notes/todo.md",
		callCompound,
	); err != nil {
		return err
	}

	// 覆盖改写：forward 与 inverse 都带完整 content，edit 的 diff 靠它。
	rewrite, err := write("src/main.go", mainV2, callRewrite)
	if err != nil {
		return err
	}

	// 撤销记录：先写一份可撤的东西，再从链尾撤掉它。
	if _, err := write("scratch/undo-me.txt", "temporary\n", ""); err != nil {
		return err
	}
	if _, err := chain.Undo(w); err != nil {
		return fmt.Errorf("undo: %w", err)
	}

	// 会话库：三段不同 (cwd, provider, model) 的会话，最新一段是多轮工具链。
	st, err := store.Open(db)
	if err != nil {
		return err
	}
	defer st.Close()

	now := time.Now().UnixMilli()

	// 旧会话一：只聊天，没有工具调用。
	legacy, err := st.Resume(root, "deepseek", "demo-legacy")
	if err != nil {
		return err
	}
	legacyBase := now - 27*60*60*1000
	if err := st.Append(legacy,
		store.Event{
			Type: "message", Role: "user",
			Content: "先看看这个演示工程里有什么。", Time: legacyBase,
		},
		store.Event{
			Type: "message", Role: "assistant", Dir: "out",
			Content: "src/main.go、src/util.go、notes/todo.md，还有一个 README。",
			Time:    legacyBase + 1000,
		},
	); err != nil {
		return err
	}

	// 旧会话二：模型声称删除了草稿，链里也有同 call 的记录。
	review, err := st.Resume(root, "deepseek", "demo-review")
	if err != nil {
		return err
	}
	reviewBase := now - 2*60*60*1000
	if err := st.Append(review,
		store.Event{
			Type: "message", Role: "user",
			Content: "把 notes/draft.md 删掉，顺手看一下 todo。", Time: reviewBase,
		},
		store.Event{
			Type: "message", Role: "assistant", Dir: "out",
			Content: "先删草稿。", Time: reviewBase + 1000,
			ToolCalls: []store.ToolCall{{
				ID: callRm, Name: "bash",
				Arguments: `{"script":"rm notes/draft.md"}`,
			}},
		},
		store.Event{
			Type: "message", Role: "tool", Time: reviewBase + 2000,
			ToolCallID: callRm, Content: rmReply.Output,
			FsSeq: rmReply.Seq, FsGroup: rmReply.Group,
			FsChanged: rmReply.Changed, FsAtoms: atomRefs(rmReply.Atoms),
		},
		store.Event{
			Type: "message", Role: "assistant", Dir: "out",
			Content: "已删除 notes/draft.md。", Time: reviewBase + 3000,
		},
	); err != nil {
		return err
	}

	// 最新会话：user → assistant(两个 tool_calls) → tool(成功) → tool(失败)
	// → assistant(正文) → todo。其中一个 call 故意不在链里，用来展示
	// NO CHAIN RECORD；失败结果也让消息流有 Critical 红点。
	const missingCall = "call_claimed_missing"
	latest, err := st.Resume(root, "deepseek", "demo-model")
	if err != nil {
		return err
	}
	latestBase := now - 5000
	if err := st.Append(latest,
		store.Event{
			Type: "message", Role: "user",
			Content: "检查 src/main.go 的改写，再补一下 README 和 todo。",
			Time:    latestBase,
		},
		store.Event{
			Type: "message", Role: "assistant", Dir: "out",
			Content: "先改写 src/main.go，再补 README。", Time: latestBase + 1000,
			ToolCalls: []store.ToolCall{
				{
					ID: callRewrite, Name: "write",
					Arguments: fmt.Sprintf(`{"path":"src/main.go","content":%q}`, mainV2),
				},
				{
					ID: missingCall, Name: "bash",
					Arguments: `{"script":"printf '补充 demo 说明\n' >> README.md"}`,
				},
			},
		},
		store.Event{
			Type: "message", Role: "tool", Time: latestBase + 2000,
			ToolCallID: callRewrite, Content: rewrite.Output,
			FsSeq: rewrite.Seq, FsGroup: rewrite.Group,
			FsChanged: rewrite.Changed, FsAtoms: atomRefs(rewrite.Atoms),
		},
		store.Event{
			Type: "message", Role: "tool", Time: latestBase + 2500,
			ToolCallID: missingCall,
			Content:    "Error: bash: README.md: permission denied",
		},
		store.Event{
			Type: "message", Role: "assistant", Dir: "out",
			Content: "main.go 已改写；README 的追加失败，需要你确认权限后再试。",
			Time:    latestBase + 3000,
		},
		store.Event{
			Type: "todo", Time: latestBase + 4000,
			Items: []store.TodoItem{
				{Content: "改写 src/main.go", Status: "done"},
				{Content: "补 README 的第二段", Status: "pending"},
				{Content: "复查 main.go 的 diff", Status: "in_progress"},
			},
		},
	); err != nil {
		return err
	}

	return summarize(w, chain, st, root, db)
}

// atomRefs 把 filesystem 的原子回执折成会话里存的那份引用。
func atomRefs(atoms []filesystem.Atom) []store.AtomRef {
	out := make([]store.AtomRef, 0, len(atoms))
	for _, atom := range atoms {
		out = append(out, store.AtomRef{
			Stage: atom.Stage, Seq: atom.Seq, Exit: atom.Exit, Skipped: atom.Skipped,
		})
	}
	return out
}

func summarize(w *world.World, chain *world.Chain, st *store.Store, root, db string) error {
	records, err := chain.Records()
	if err != nil {
		return err
	}
	fmt.Printf("root    %s\n", root)
	fmt.Printf("db      %s\n", db)
	fmt.Printf("chain   %d records\n", len(records))
	for _, record := range records {
		fmt.Printf("  #%d  %-18s kind=%-4s call=%-18s paths=%v\n",
			record.Seq, record.Cmd, record.Kind, record.Call, record.Paths())
	}

	fmt.Println("files")
	for _, name := range []string{"README.md", "src/main.go", "src/util.go", "notes/todo.md", "assets/mode.txt"} {
		content, err := w.Read(name)
		if err != nil {
			return fmt.Errorf("summary %s: %w", name, err)
		}
		fmt.Printf("  %-16s %d bytes\n", name, len(content))
	}

	sessions, err := st.List()
	if err != nil {
		return err
	}
	fmt.Printf("sessions %d\n", len(sessions))
	for _, session := range sessions {
		fmt.Printf("  %s  events=%d  title=%q\n", session.ID(), len(session.Events), sessionFirstUser(session.Events))
		for _, event := range session.Events {
			if event.Role == "tool" {
				fmt.Printf("    tool_call_id=%s fs_seq=%d fs_group=%s\n",
					event.ToolCallID, event.FsSeq, event.FsGroup)
			}
		}
	}
	return nil
}

func sessionFirstUser(events []store.Event) string {
	for _, event := range events {
		if event.Role == "user" {
			return event.Content
		}
	}
	return ""
}

// resetDir 清空演示目录。拒绝文件系统根与当前工作目录：这是不可逆操作。
func resetDir(path string) error {
	cleaned := filepath.Clean(path)
	if cleaned == filepath.Dir(cleaned) {
		return fmt.Errorf("拒绝清空文件系统根：%s", cleaned)
	}
	if cwd, err := os.Getwd(); err == nil && filepath.Clean(cwd) == cleaned {
		return fmt.Errorf("拒绝清空当前工作目录：%s", cleaned)
	}
	return os.RemoveAll(cleaned)
}
