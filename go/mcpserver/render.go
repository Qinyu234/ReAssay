package mcpserver

import (
	"fmt"
	"reassay/store"
	"strings"
)

func render(context *Context, reads []ReadView, budget int, prefix, summary string) (text string, dropped int, truncated bool) {
	keep := len(reads)
	text = contextText(context, reads, keep, prefix, summary)
	for len(text) > budget && keep > 0 {
		keep--
		dropped++
		text = contextText(context, reads, keep, prefix, summary)
	}
	if len(text) > budget {
		runes := []rune(text)
		if len(runes) > budget {
			text = string(runes[:budget]) + "\n… (context truncated by budget)"
		}
		truncated = true
	}
	return text, dropped, truncated
}

func contextText(context *Context, reads []ReadView, keep int, prefix, summary string) string {
	var b strings.Builder
	if strings.TrimSpace(summary) != "" {
		b.WriteString("# Earlier summary\n")
		b.WriteString(strings.TrimSpace(summary))
		b.WriteString("\n\n")
	}
	if strings.TrimSpace(prefix) != "" {
		b.WriteString(strings.TrimSpace(prefix))
		b.WriteString("\n\n")
	}
	b.WriteString("You work in a reversible world: every write leaves an inverse and can be undone; reads change nothing.\n")
	b.WriteString("Below is what has happened up to this moment.\n\n")
	b.WriteString("# Goal\n")
	b.WriteString(context.Task)
	b.WriteString("\n\n# World\n")
	writeContextWorld(&b, context)
	writeContextChanges(&b, context.Changed)
	writeContextReads(&b, reads[:keep])
	if len(context.Todo) > 0 {
		b.WriteString("\n# Todo\n")
		b.WriteString(store.RenderTodo(context.Todo))
	}
	return b.String()
}

func writeContextWorld(b *strings.Builder, context *Context) {
	fmt.Fprintf(b, "chain head #%d", context.Chain.Head)
	if context.Chain.Hash != "" {
		fmt.Fprintf(b, " (%s)", short(context.Chain.Hash))
	}
	fmt.Fprintf(b, "; %d paths changed, %d paths read.\n", len(context.Changed), len(context.Reads))
}

func writeContextChanges(b *strings.Builder, changes []Change) {
	if len(changes) == 0 {
		return
	}
	b.WriteString("\n# Changed (most recent first)\n")
	for _, change := range changes {
		fmt.Fprintf(b, "- %s (chain #%d", change.Path, change.Seq)
		if change.Cmd != "" {
			fmt.Fprintf(b, ", %s", oneLine(change.Cmd))
		}
		b.WriteString(")\n")
	}
}

func writeContextReads(b *strings.Builder, reads []ReadView) {
	if len(reads) == 0 {
		return
	}
	b.WriteString("\n# Read (no need to read again unless you want the latest version; entries marked (stale) mean the world has changed)\n")
	for _, read := range reads {
		fmt.Fprintf(b, "- %s", read.Path)
		if read.Digest8 != "" {
			fmt.Fprintf(b, " @ %s", read.Digest8)
		}
		if read.At != "" {
			fmt.Fprintf(b, " (%s", read.At)
			if read.Times > 1 {
				fmt.Fprintf(b, ", read %d times", read.Times)
			}
			b.WriteString(")")
		}
		if read.Stale {
			b.WriteString(" [stale]")
		}
		b.WriteString("\n")
	}
}

func short(hash string) string {
	if len(hash) <= 8 {
		return hash
	}
	return hash[:8]
}

func oneLine(cmd string) string {
	cmd = strings.ReplaceAll(cmd, "\n", " ")
	cmd = strings.ReplaceAll(cmd, "\t", " ")
	if len([]rune(cmd)) > 80 {
		return string([]rune(cmd)[:80]) + "…"
	}
	return cmd
}
