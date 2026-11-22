// cmd/cases 跑「项目完成」用例，给人和 agent 看同一份结论。
//
// 和 `go test ./cases` 的区别：这里能按 id 前缀挑一格、能出机器可读的 JSON。
// 用例本身住在 go/cases（数据在 testdata），断言在那边，这里只管跑和报。
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"reassay/cases"
)

type outcome struct {
	ID      string   `json:"id"`
	Lang    string   `json:"lang"`
	Title   string   `json:"title"`
	OK      bool     `json:"ok"`
	Records int      `json:"records,omitempty"`
	Ops     []string `json:"ops,omitempty"`
	Elapsed int64    `json:"elapsed_ms"`
	Error   string   `json:"error,omitempty"`
}

func main() {
	dir := flag.String("dir", "cases/testdata", "用例目录（相对 go/）")
	only := flag.String("only", "", "只跑 id 以它开头的用例（如 go-、rust-、c-）")
	asJSON := flag.Bool("json", false, "输出 JSON 数组")
	flag.Parse()

	dirs, err := cases.Discover(*dir)
	if err != nil {
		fail(err)
	}

	var results []outcome
	failed := 0
	for _, caseDir := range dirs {
		plan, err := cases.Load(caseDir)
		if err != nil {
			fail(err)
		}
		if *only != "" && !strings.HasPrefix(plan.ID, *only) {
			continue
		}
		started := time.Now()
		report, runErr := cases.Run(context.Background(), caseDir, output(*asJSON))
		item := outcome{
			ID: plan.ID, Lang: plan.Lang, Title: plan.Title,
			OK: runErr == nil, Records: report.Records,
			Elapsed: time.Since(started).Milliseconds(),
		}
		for _, kind := range report.Ops {
			item.Ops = append(item.Ops, string(kind))
		}
		if runErr != nil {
			item.Error = runErr.Error()
			failed++
		}
		results = append(results, item)
	}
	if len(results) == 0 {
		fail(fmt.Errorf("没有匹配的用例：-only %q", *only))
	}

	if *asJSON {
		raw, err := json.MarshalIndent(results, "", "  ")
		if err != nil {
			fail(err)
		}
		fmt.Println(string(raw))
	} else {
		for _, item := range results {
			mark := "ok  "
			if !item.OK {
				mark = "FAIL"
			}
			fmt.Printf("%s %-16s %-4s %4d 条记录 %6d ms  %s\n",
				mark, item.ID, item.Lang, item.Records, item.Elapsed, item.Title)
			if !item.OK {
				fmt.Printf("     %s\n", strings.ReplaceAll(item.Error, "\n", "\n     "))
			}
		}
		fmt.Printf("\n%d 个用例，%d 个失败\n", len(results), failed)
	}
	if failed > 0 {
		os.Exit(1)
	}
}

// output 决定用例日志往哪写：出 JSON 时全部压到 stderr，别把 stdout 弄脏。
func output(asJSON bool) *os.File {
	if asJSON {
		return os.Stderr
	}
	return os.Stdout
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "cases:", err)
	os.Exit(2)
}
