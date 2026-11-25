package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"reassay/store"
)

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func appendSystem(system, block string) string {
	if block == "" {
		return system
	}
	if system == "" {
		return block
	}
	return system + "\n\n" + block
}

func withTodo(system string, session *store.Session) string {
	items, ok := session.LastTodo()
	if !ok {
		return system
	}
	return appendSystem(system, "Current list:\n"+store.RenderTodo(items))
}

func gatherInput(args []string) (string, error) {
	switch {
	case len(args) == 0:
		b, err := io.ReadAll(os.Stdin)
		return string(b), err
	case len(args) == 1 && args[0] == "-":
		b, err := io.ReadAll(os.Stdin)
		return string(b), err
	case len(args) == 1 && isFile(args[0]):
		b, err := os.ReadFile(args[0])
		return string(b), err
	default:
		return strings.Join(args, " "), nil
	}
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func loadDotEnv() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	root := store.Root(dir)
	b, err := os.ReadFile(filepath.Join(root, ".env"))
	if err != nil {
		return root
	}
	sc := bufio.NewScanner(strings.NewReader(string(b)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), "\"'")
		if k == "" || os.Getenv(k) != "" {
			continue
		}
		os.Setenv(k, v)
	}
	return root
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, "msg: "+msg)
	os.Exit(1)
}
