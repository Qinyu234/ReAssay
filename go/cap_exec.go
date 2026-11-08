package main

import (
	"fmt"
	"strconv"
	"time"
)

// exec runs one shell command in the world root. It is the only capability whose
// effect is outside the state table: the process changes bytes, and the runtime
// records what changed afterwards instead of pretending to have caused it.
//
// It deliberately declares no inverse. One command can touch many files, and the
// inverse grammar is one instruction; inventing a multi-file undo would be a
// claim the system cannot keep. The frame therefore carries no backward command,
// and undo refuses it by name rather than doing something surprising.

const (
	defaultExecTimeout = 60 * time.Second
	maxExecTimeout     = 10 * time.Minute
	maxExecChanges     = 256
)

func init() {
	registerCapability("exec", &Capability{
		Prefix: "exec", Tool: "Exec", Permission: PermExecute, Name: "exec",
		External: true, AuthRef: "local:exec", Meta: []string{"timeout"},
		Summary: `exec "<command>" [@timeout=seconds]: run bash -c in the world root; records exit code, output, and the files the command changed`,
		Translate: func(args []string, meta map[string]string) (Request, error) {
			if len(args) != 1 {
				return Request{}, fmt.Errorf(`usage: exec "<command>" [@timeout=seconds]`)
			}
			timeout := defaultExecTimeout
			if raw, ok := meta["timeout"]; ok {
				n, err := strconv.Atoi(raw)
				if err != nil || n < 1 || time.Duration(n)*time.Second > maxExecTimeout {
					return Request{}, fmt.Errorf("timeout must be 1..%d seconds, got %q",
						int(maxExecTimeout/time.Second), raw)
				}
				timeout = time.Duration(n) * time.Second
			}
			return Request{Args: []Arg{
				{Name: "command", Value: args[0]},
				{Name: "timeout", Value: timeout.String()},
			}}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			module, ok := j.Module.(*fsModule)
			if !ok || module.Root == "" {
				return CapResult{}, fmt.Errorf("%w: exec needs a world root", ErrNoImport)
			}
			timeout, err := time.ParseDuration(j.Request.Get("timeout"))
			if err != nil {
				return CapResult{}, err
			}
			started := time.Now()
			out, code, runErr := module.Run(j.Request.Get("command"), timeout)
			elapsed := time.Since(started).Round(time.Millisecond)

			after, err := module.Snapshot()
			if err != nil {
				return CapResult{}, err
			}
			changes := diffWorlds(j.World, after)
			recorded := changes
			dropped := 0
			if len(recorded) > maxExecChanges {
				dropped = len(recorded) - maxExecChanges
				recorded = recorded[:maxExecChanges]
			}

			text := fmt.Sprintf("exit=%d duration=%s changed=%d\n%s", code, elapsed, len(changes), trimOutput(out))
			if dropped > 0 {
				text += fmt.Sprintf("\n…[%d more files changed, not recorded]\n", dropped)
			}
			if runErr != nil {
				text += "\n" + runErr.Error()
			}
			return CapResult{Changes: recorded, Out: []byte(text)}, nil
		},
	})
}

// trimOutput keeps both ends of a command's output. A compiler prints the first
// error near the top and the summary at the bottom, and the middle is the part a
// model does not need to read to act.
func trimOutput(out string) string {
	const edge = 1500
	if len(out) <= 2*edge {
		return out
	}
	return out[:edge] + "\n…[middle omitted]\n" + out[len(out)-edge:]
}
