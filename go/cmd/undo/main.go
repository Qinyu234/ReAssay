// Command undo 把世界退回若干步之前。
//
// 指令链里存着每条写指令的逆元，所以撤销不需要世界记性好，只要链在。
// 链是线性的：只能从尾巴开始撤。
package main

import (
	"flag"
	"fmt"
	"os"

	"reassay/world"
)

func main() {
	dir := flag.String("dir", ".", "世界根目录")
	count := flag.Int("n", 1, "撤销最后几条命令")
	list := flag.Bool("list", false, "只列出指令链，不撤销")
	group := flag.String("g", "", "只撤链尾的这一组（group 号）")
	last := flag.Bool("last", false, "只撤链尾那一组")
	flag.Parse()

	if err := run(*dir, *count, *list, *group, *last); err != nil {
		fmt.Fprintln(os.Stderr, "undo:", err)
		os.Exit(1)
	}
}

func run(dir string, count int, list bool, group string, last bool) error {
	if group != "" && last {
		return fmt.Errorf("-g 和 -last 只能给一个")
	}
	w, err := world.Open(dir)
	if err != nil {
		return err
	}
	chain, err := world.OpenChain(w.State())
	if err != nil {
		return err
	}
	records, err := chain.Records()
	if err != nil {
		return err
	}
	if len(records) == 0 {
		return fmt.Errorf("链是空的：%s", chain.Path())
	}

	if list {
		for _, record := range records {
			group := record.Group
			if group == "" {
				group = "—"
			}
			fmt.Printf("%d\t%s\t组 %s\t%d 条指令\n", record.Seq, record.Cmd, group, len(record.Pairs))
		}
		if head, ok, err := chain.HeadHash(); err != nil {
			return err
		} else if ok {
			fmt.Printf("链头 %d 的摘要 %s\n", records[len(records)-1].Seq, head[:16])
		}
		return nil
	}

	byGroup := group != "" || last
	if byGroup {
		if last {
			group = records[len(records)-1].Group
		}
		if tail := records[len(records)-1].Group; group != tail {
			return fmt.Errorf("组 %s 不在链尾，不能只撤它", group)
		}
		var selected []world.Record
		for index := len(records) - 1; index >= 0 && records[index].Group == group; index-- {
			// 和 UndoGroup 保持同一条规则：旧链里可能残留空组的撤销记录，
			// 它不能被并进空组一起撤，否则就是一次重做多步。
			if group == "" && records[index].Kind == world.KindUndo {
				break
			}
			selected = append(selected, records[index])
		}
		for index := len(selected) - 1; index >= 0; index-- {
			fmt.Printf("撤销 %d\t%s\n", selected[index].Seq, selected[index].Cmd)
		}
		undone, err := chain.UndoGroup(w, group)
		if err != nil {
			return err
		}
		head, err := chain.Head()
		if err != nil {
			return err
		}
		fmt.Printf("已撤销 %d 条，记为一笔新的指令（seq %d）；再撤一次会重做。\n", undone, head)
		return nil
	}

	for _, record := range records[len(records)-min(count, len(records)):] {
		fmt.Printf("撤销 %d\t%s\n", record.Seq, record.Cmd)
	}
	undone, err := chain.UndoN(w, count)
	if err != nil {
		return err
	}
	fmt.Printf("已撤销 %d 条，记为一笔新的指令（seq %d）；再撤一次会重做。\n", count, undone.Seq)
	return nil
}
