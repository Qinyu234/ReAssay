package main

import (
	"flag"
	"fmt"
	"os"

	"reassay/commentlint"
)

func main() {
	root := flag.String("root", ".", "扫描根目录")
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "用法: commentlint [-root <dir>]")
		os.Exit(2)
	}
	findings, err := commentlint.Scan(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "注释检查错误：", err)
		os.Exit(2)
	}
	for _, finding := range findings {
		fmt.Printf("%s:%d:%d: %s\n", finding.Path, finding.Line, finding.Column, finding.Text)
	}
	if len(findings) > 0 {
		fmt.Printf("注释检查失败：%d 处\n", len(findings))
		os.Exit(1)
	}
	fmt.Println("注释检查通过")
}
