package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"reassay/desktop"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "reassay: "+err.Error())
		os.Exit(1)
	}
}

func run() error {
	flags := flag.NewFlagSet("reassay", flag.ContinueOnError)
	root := flags.String("root", ".", "workspace root")
	addr := flags.String("addr", "127.0.0.1:8791", "loopback listen address")
	static := flags.String("static", defaultStaticDir(), "frontend static directory")
	noBrowser := flags.Bool("no-browser", false, "print the local URL without launching a browser")
	if err := flags.Parse(os.Args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %s", flags.Arg(0))
	}
	handler, err := NewHandler(*root, desktop.Handler(*static))
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	return desktop.Run(ctx, desktop.Config{
		StaticDir: *static,
		Addr:      *addr,
		NoBrowser: *noBrowser,
		Handler:   handler,
	})
}

func defaultStaticDir() string {
	for _, candidate := range []string{"web", "../web", "../../web", "../../../web"} {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return "web"
}
