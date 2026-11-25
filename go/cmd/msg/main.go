package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"reassay/agent"
	"reassay/filesystem"
	"reassay/hlc"
	"reassay/llm"
	"reassay/store"
	"reassay/world"
)

type msgOptions struct {
	provider    string
	model       string
	system      string
	maxTokens   int
	temperature float64
	stream      bool
	raw         bool
	tools       bool
	owner       string
	project     string
	db          string
}

func main() {
	opts := parseOptions()
	loadDotEnv()
	opts.provider = firstNonEmpty(opts.provider, os.Getenv("LLM_PROVIDER"), "openai")
	opts.model = firstNonEmpty(opts.model, os.Getenv("LLM_MODEL"))
	if opts.model == "" {
		fail("must pass -model, or set LLM_MODEL in .env")
	}
	text, err := gatherInput(flag.Args())
	if err != nil {
		fail(err.Error())
	}
	text = strings.TrimSpace(text)
	if text == "" {
		fail("no message content")
	}
	workspace, err := os.Getwd()
	if err != nil {
		fail(err.Error())
	}
	dbStore, err := store.Open(firstNonEmpty(opts.db, os.Getenv("REASSAY_DB")))
	if err != nil {
		fail(err.Error())
	}
	defer dbStore.Close()
	session, err := dbStore.Resume(workspace, opts.provider, opts.model)
	if err != nil {
		fail(err.Error())
	}
	if err := runTurn(context.Background(), opts, workspace, text, session); err != nil {
		fail(err.Error())
	}
}

func parseOptions() msgOptions {
	provider := flag.String("provider", "", "provider name, or an http(s) address (sent in OpenAI shape); defaults to openai")
	model := flag.String("model", "", "model name, passed to the provider verbatim; LLM_MODEL in .env also works")
	system := flag.String("system", "", "system prompt, applies to this call only and is not written to the log")
	maxTokens := flag.Int("max", 0, "max output tokens; 0 = use the provider default")
	temperature := flag.Float64("temp", -1, "sampling temperature; negative = do not send")
	stream := flag.Bool("stream", true, "stream the response (only the OpenAI shape supports it; disable to wait for the whole reply)")
	raw := flag.Bool("raw", false, "print the provider's raw response to stderr (non-streaming only)")
	tools := flag.Bool("tools", false, "register tools: reversible bash + read/write/edit/todo (backed by the FS manager)")
	owner := flag.String("owner", "", "registration name under the virtual root; defaults to the current OS user name")
	project := flag.String("project", "", "project name of the mount point; defaults to the base name of the project root")
	db := flag.String("db", "", "database file path; defaults to REASSAY_DB, then ~/.reassay/reassay.db")
	flag.Parse()
	return msgOptions{
		provider: *provider, model: *model, system: *system, maxTokens: *maxTokens,
		temperature: *temperature, stream: *stream, raw: *raw, tools: *tools,
		owner: *owner, project: *project, db: *db,
	}
}

func runTurn(ctx context.Context, opts msgOptions, workspace, text string, session *store.Session) error {
	manager, chain, err := openToolWorld(opts, workspace)
	if err != nil {
		return err
	}
	history := session.History()
	messages := session.Messages()
	environmentNotice(opts, session, chain, &text)
	req := buildRequest(opts, text, withTodo(opts.system, session), messages)
	client := llm.NewClient()
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, 300*time.Second)
	defer cancel()
	resp, transcript, fsResults, elapsed, err := callModel(ctx, opts, req, client, manager, start)
	return logTurn(session, history, messages, text, resp, transcript, fsResults, elapsed, err, opts.raw)
}

func openToolWorld(opts msgOptions, workspace string) (*filesystem.Manager, *world.Chain, error) {
	if !opts.tools {
		return nil, nil, nil
	}
	fsWorld, err := world.Open(".")
	if err != nil {
		return nil, nil, fmt.Errorf("cannot open world: %w", err)
	}
	chain, err := world.OpenChain(fsWorld.State())
	if err != nil {
		return nil, nil, fmt.Errorf("cannot open command chain: %w", err)
	}
	mount, err := resolveMount(opts.owner, opts.project, workspace)
	if err != nil {
		return nil, nil, err
	}
	manager, err := filesystem.New(fsWorld, chain, mount)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot start FS manager: %w", err)
	}
	clock, err := hlc.Open(fsWorld.State())
	if err != nil {
		return nil, nil, fmt.Errorf("cannot open logical clock: %w", err)
	}
	manager.Clock = clock
	fmt.Fprintf(os.Stderr, "namespace %s\n", mount.Path())
	return manager, chain, nil
}

func environmentNotice(opts msgOptions, session *store.Session, chain *world.Chain, text *string) string {
	if !opts.tools {
		return ""
	}
	tail, ok, err := chain.Tail()
	if err != nil {
		fail("cannot read chain tail: " + err.Error())
	}
	interrupt, interrupted, err := chain.Interrupted()
	if err != nil {
		fail("cannot read interrupt marker: " + err.Error())
	}
	notice := strings.Join(notices(tail, ok, session.LastFsSeq(), interrupt, interrupted), "\n")
	if notice != "" {
		if err := session.Append(store.Event{Type: "notice", Dir: "out", Content: notice}); err != nil {
			fail("cannot write to session: " + err.Error())
		}
		*text = "[environment] " + notice + "\n\n" + *text
	}
	return notice
}

}
