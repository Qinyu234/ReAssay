package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// process runs a Compiler artifact in the world root. The only input is an
// artifact digest — never a free shell string. Effects are observed into history
// the same way the old free-exec path did, but without bash -c.

const (
	defaultProcessTimeout = 60 * time.Second
	maxProcessTimeout     = 10 * time.Minute
	maxProcessChanges     = 256
)

func init() {
	registerCapability("process", &Capability{
		Prefix: "process", Tool: "Process", Permission: PermExecute, Name: "process",
		External: true, AuthRef: "local:process", Meta: []string{"timeout"},
		Summary: `process "<artifact>" [@timeout=seconds]: run a Compiler artifact in the world root; records exit, output, and file changes`,
		Translate: func(args []string, meta map[string]string) (Request, error) {
			if len(args) != 1 {
				return Request{}, fmt.Errorf(`usage: process "<artifact>" [@timeout=seconds]`)
			}
			timeout := defaultProcessTimeout
			if raw, ok := meta["timeout"]; ok {
				n, err := strconv.Atoi(raw)
				if err != nil || n < 1 || time.Duration(n)*time.Second > maxProcessTimeout {
					return Request{}, fmt.Errorf("timeout must be 1..%d seconds, got %q",
						int(maxProcessTimeout/time.Second), raw)
				}
				timeout = time.Duration(n) * time.Second
			}
			return Request{Args: []Arg{
				{Name: "artifact", Value: args[0]},
				{Name: "timeout", Value: timeout.String()},
			}}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			module, ok := j.Module.(*fsModule)
			if !ok || module.Root == "" {
				return CapResult{}, fmt.Errorf("%w: process needs a world root", ErrNoImport)
			}
			timeout, err := time.ParseDuration(j.Request.Get("timeout"))
			if err != nil {
				return CapResult{}, err
			}
			artID := j.Request.Get("artifact")
			art, err := loadScriptArtifact(j.Store, artID)
			if err != nil {
				return CapResult{}, err
			}
			scriptPath, err := materializeArtifact(j.Store, artID, art)
			if err != nil {
				return CapResult{}, err
			}
			started := time.Now()
			out, code, runErr := module.RunArgv([]string{shellPath(), scriptPath}, timeout)
			elapsed := time.Since(started).Round(time.Millisecond)

			after, err := module.Snapshot()
			if err != nil {
				return CapResult{}, err
			}
			changes := diffWorlds(j.World, after)
			recorded := changes
			dropped := 0
			if len(recorded) > maxProcessChanges {
				dropped = len(recorded) - maxProcessChanges
				recorded = recorded[:maxProcessChanges]
			}

			text := fmt.Sprintf("artifact=%s exit=%d duration=%s changed=%d\n%s",
				ShortID(artID), code, elapsed, len(changes), trimOutput(out))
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

// materializeArtifact writes the script body beside the object store so Process
// can hand bash a file path (not -c). The path is under the state root, outside
// the world tree, so a snapshot cannot mistake it for world content.
func materializeArtifact(store *Store, artID string, art scriptArtifact) (string, error) {
	body, err := store.Get(art.Body)
	if err != nil {
		return "", fmt.Errorf("process: artifact body missing: %w", err)
	}
	dir := filepath.Join(store.Root(), "artifacts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, artID)
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	tmp, err := os.CreateTemp(dir, ".art-*")
	if err != nil {
		return "", err
	}
	name := tmp.Name()
	if _, err := tmp.Write(body); err != nil {
		tmp.Close()
		os.Remove(name)
		return "", err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return "", err
	}
	if err := os.Chmod(name, 0o755); err != nil {
		os.Remove(name)
		return "", err
	}
	if err := os.Rename(name, path); err != nil {
		os.Remove(name)
		// Another process may have won the race; reuse theirs.
		if _, statErr := os.Stat(path); statErr == nil {
			return path, nil
		}
		return "", err
	}
	return path, nil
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
