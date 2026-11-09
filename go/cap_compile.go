package main

import (
	"encoding/json"
	"fmt"
)

// compile turns an FS-registered script (a committed world path) into a
// content-addressed artifact. The artifact is what Process runs — callers never
// hand the runtime a free command string.

const artifactVersion = 1

// scriptArtifact is the Compiler product. Body is the plaintext sha256 of the
// script bytes already in the object store; Interp names the fixed runner
// Process may use. Kind stays "script" until a native binary path exists.
type scriptArtifact struct {
	V      int    `json:"v"`
	Kind   string `json:"kind"`
	Source string `json:"source"`
	Body   string `json:"body"`
	Interp string `json:"interp"`
}

func init() {
	registerCapability("compile", &Capability{
		Prefix: "compile", Tool: "Compiler", Permission: PermExecute, Name: "compile",
		Summary: `compile "<script-path>": FS-registered script → content-addressed artifact for Process`,
		Translate: func(args []string, meta map[string]string) (Request, error) {
			if len(args) != 1 {
				return Request{}, fmt.Errorf(`usage: compile "<script-path>"`)
			}
			_ = meta
			return Request{Target: args[0]}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			path := j.Request.Target
			blob, ok := j.World[path]
			if !ok {
				return CapResult{}, fmt.Errorf("compile: %s is not a registered FS script in the committed world", path)
			}
			if !j.Store.Has(blob) {
				return CapResult{}, fmt.Errorf("%w: script body %s", ErrNoBlob, blob)
			}
			art := scriptArtifact{
				V: artifactVersion, Kind: "script",
				Source: path, Body: blob, Interp: "bash",
			}
			raw, err := json.Marshal(art)
			if err != nil {
				return CapResult{}, err
			}
			id, err := j.Store.Put(raw)
			if err != nil {
				return CapResult{}, err
			}
			text := fmt.Sprintf("artifact=%s source=%s body=%s interp=%s\n", id, path, ShortID(blob), art.Interp)
			return CapResult{Out: []byte(text)}, nil
		},
	})
}

func loadScriptArtifact(store *Store, id string) (scriptArtifact, error) {
	raw, err := store.Get(id)
	if err != nil {
		return scriptArtifact{}, fmt.Errorf("process: unknown artifact %s: %w", ShortID(id), err)
	}
	var art scriptArtifact
	if err := json.Unmarshal(raw, &art); err != nil {
		return scriptArtifact{}, fmt.Errorf("process: %s is not a Compiler artifact", ShortID(id))
	}
	if art.V != artifactVersion || art.Kind != "script" || art.Body == "" || art.Interp != "bash" {
		return scriptArtifact{}, fmt.Errorf("process: unsupported artifact %s (kind=%q interp=%q)", ShortID(id), art.Kind, art.Interp)
	}
	return art, nil
}
