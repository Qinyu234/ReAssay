package main

import (
	"flag"
	"fmt"
	"os"

	"reassay/world"
)

func main() {
	dir := flag.String("dir", ".", "world root directory")
	count := flag.Int("n", 1, "undo the last N commands")
	list := flag.Bool("list", false, "only list the command chain, do not undo")
	group := flag.String("g", "", "only undo this group at the chain tail (group number)")
	last := flag.Bool("last", false, "only undo the group at the chain tail")
	flag.Parse()

	if err := run(*dir, *count, *list, *group, *last); err != nil {
		fmt.Fprintln(os.Stderr, "undo:", err)
		os.Exit(1)
	}
}

func run(dir string, count int, list bool, group string, last bool) error {
	if group != "" && last {
		return fmt.Errorf("only one of -g and -last may be given")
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
		return fmt.Errorf("the chain is empty: %s", chain.Path())
	}

	if list {
		for _, record := range records {
			group := record.Group
			if group == "" {
				group = "—"
			}
			fmt.Printf("%d\t%s\tgroup %s\t%d operations\n", record.Seq, record.Cmd, group, len(record.Pairs))
		}
		if head, ok, err := chain.HeadHash(); err != nil {
			return err
		} else if ok {
			fmt.Printf("chain head %d digest %s\n", records[len(records)-1].Seq, head[:16])
		}
		return nil
	}

	byGroup := group != "" || last
	if byGroup {
		if last {
			group = records[len(records)-1].Group
		}
		if tail := records[len(records)-1].Group; group != tail {
			return fmt.Errorf("group %s is not at the chain tail, so it cannot be undone alone", group)
		}
		var selected []world.Record
		for index := len(records) - 1; index >= 0 && records[index].Group == group; index-- {
			if group == "" && records[index].Kind == world.KindUndo {
				break
			}
			selected = append(selected, records[index])
		}
		for index := len(selected) - 1; index >= 0; index-- {
			fmt.Printf("undo %d\t%s\n", selected[index].Seq, selected[index].Cmd)
		}
		undone, err := chain.UndoGroup(w, group)
		if err != nil {
			return err
		}
		head, err := chain.Head()
		if err != nil {
			return err
		}
		fmt.Printf("undid %d record(s), recorded as a new command (seq %d); undoing again redoes them.\n", undone, head)
		return nil
	}

	for _, record := range records[len(records)-min(count, len(records)):] {
		fmt.Printf("undo %d\t%s\n", record.Seq, record.Cmd)
	}
	undone, err := chain.UndoN(w, count)
	if err != nil {
		return err
	}
	fmt.Printf("undid %d record(s), recorded as a new command (seq %d); undoing again redoes them.\n", count, undone.Seq)
	return nil
}
