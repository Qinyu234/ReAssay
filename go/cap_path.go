package main

import (
	"fmt"
)

// The four path capabilities. They are the ones whose inverse depends on the
// second path's prior state, and delete/restore are a matched pair: delete
// leaves a tombstone (bytes stay in the object store), restore lifts it.

func init() {
	registerCapability("copy_path", &Capability{
		Prefix: "copy_path", Tool: "CopyPath", Permission: PermWrite, Name: "copy_path",
		Mutates: true, Meta: []string{CodeOverTombstoneArg},
		// A copy writes a second name, so both are inside the grant's scope.
		Targets: func(r Request) []string { return []string{r.Target, r.Get("to")} },
		Summary: "copy a file; the content is already in the object store, so it is not stored twice",
		Translate: func(args []string, meta map[string]string) (Request, error) {
			if len(args) != 2 {
				return Request{}, fmt.Errorf("usage: copy_path <path> <to>")
			}
			out := []Arg{{Name: "to", Value: args[1]}}
			if override, ok := meta[CodeOverTombstoneArg]; ok {
				out = append(out, Arg{Name: CodeOverTombstoneArg, Value: override})
			}
			return Request{Target: args[0], Args: out}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			from := j.World[j.Request.Target]
			if from == "" {
				return CapResult{}, fmt.Errorf("%w: %s", ErrNoBlob, j.Request.Target)
			}
			to := j.Request.Get("to")
			// The destination name is the one being taken over, so that is where
			// a tombstone has to speak up.
			override, err := overTombstone(j.Request)
			if err != nil {
				return CapResult{}, err
			}
			if err := j.CheckTombstone(to, override); err != nil {
				return CapResult{}, err
			}
			destText, _, err := j.Text(to)
			if err != nil {
				return CapResult{}, err
			}
			sourceText, _, err := j.Text(j.Request.Target)
			if err != nil {
				return CapResult{}, err
			}
			m := Mutation{
				Path: j.Request.Target, Args: j.Request.Args,
				Before: sourceText, After: sourceText,
				BeforeBlob: from, AfterBlob: from,
				DestPath: to, DestBefore: destText, DestAfter: sourceText,
				DestBeforeBlob: j.World[to], DestAfterBlob: from,
			}
			return CapResult{Mutation: m, Changes: m.changes()}, nil
		},
		Inverse: func(m Mutation) (string, error) {
			to := m.arg("to")
			if to == "" {
				return "", nil
			}
			if m.DestBeforeBlob == "" {
				// The destination did not exist: undoing is removing it, not
				// copying back, which would leave the name behind.
				return "delete_path " + to, nil
			}
			return ContentRestore(m, to)
		},
	})

	registerCapability("move_path", &Capability{
		Prefix: "move_path", Tool: "MovePath", Permission: PermWrite, Name: "move_path",
		Mutates: true, Meta: []string{CodeOverTombstoneArg},
		// A move empties one name and fills another; a scope that covers only the
		// source would let it write outside.
		Targets: func(r Request) []string { return []string{r.Target, r.Get("to")} },
		Summary: "rename or move a file: one write produces one frame, source and destination together",
		Translate: func(args []string, meta map[string]string) (Request, error) {
			if len(args) != 2 {
				return Request{}, fmt.Errorf("usage: move_path <path> <to>")
			}
			out := []Arg{{Name: "to", Value: args[1]}}
			if override, ok := meta[CodeOverTombstoneArg]; ok {
				out = append(out, Arg{Name: CodeOverTombstoneArg, Value: override})
			}
			return Request{Target: args[0], Args: out}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			fromBlob := j.World[j.Request.Target]
			if fromBlob == "" {
				return CapResult{}, fmt.Errorf("%w: %s", ErrNoBlob, j.Request.Target)
			}
			to := j.Request.Get("to")
			override, err := overTombstone(j.Request)
			if err != nil {
				return CapResult{}, err
			}
			if err := j.CheckTombstone(to, override); err != nil {
				return CapResult{}, err
			}
			if _, exists := j.World[to]; exists {
				// Default no-overwrite: a move that silently replaced a file
				// would need that file's bytes to be restorable, and the
				// inverse would then depend on an unrelated fact.
				return CapResult{}, fmt.Errorf("%w: %s already exists; move_path does not overwrite", ErrSameTool, to)
			}
			text, _, err := j.Text(j.Request.Target)
			if err != nil {
				return CapResult{}, err
			}
			m := Mutation{
				Path: j.Request.Target, Args: j.Request.Args,
				Before: text, After: "", BeforeBlob: fromBlob, AfterBlob: "",
				DestPath: to, DestBefore: "", DestAfter: text,
				DestBeforeBlob: "", DestAfterBlob: fromBlob,
			}
			return CapResult{Mutation: m, Changes: m.changes()}, nil
		},
		Inverse: func(m Mutation) (string, error) {
			to := m.arg("to")
			if to == "" {
				return "", nil
			}
			// Swapping the two names back is exact because the forward move
			// refused to overwrite, so the reverse move cannot collide. The flag
			// is part of the receipt, not decoration: the forward move left the
			// old name tombstoned, and the tombstone guard reads any use of that
			// name as a fresh reuse unless the caller says otherwise. Undoing a
			// move is the one caller that knows the content coming back is the
			// very content the tombstone names.
			return "move_path " + to + " " + m.Path + " @" + CodeOverTombstoneArg + "=true", nil
		},
	})

	registerCapability("delete_path", &Capability{
		Prefix: "delete_path", Tool: "DeletePath", Permission: PermWrite, Name: "delete_path",
		Mutates: true,
		Summary: "delete a file: the name goes away, the bytes stay in the object store; restore_path lifts it",
		Translate: func(args []string, _ map[string]string) (Request, error) {
			if len(args) != 1 {
				return Request{}, fmt.Errorf("usage: delete_path <path>")
			}
			return Request{Target: args[0]}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			blob := j.World[j.Request.Target]
			if blob == "" {
				return CapResult{}, fmt.Errorf("%w: %s", ErrNoBlob, j.Request.Target)
			}
			text, _, err := j.Text(j.Request.Target)
			if err != nil {
				return CapResult{}, err
			}
			m := Mutation{
				Path: j.Request.Target, Args: j.Request.Args,
				Before: text, After: "", BeforeBlob: blob, AfterBlob: "",
			}
			return CapResult{Mutation: m, Changes: m.changes()}, nil
		},
		Inverse: func(m Mutation) (string, error) {
			if m.BeforeBlob == m.AfterBlob {
				return "", nil
			}
			// The tombstone should be lifted, not overwritten: writing the
			// bytes back produces the same content but leaves a tombstone
			// record that was not there before.
			return "restore_path " + m.Path, nil
		},
	})

	registerCapability("restore_path", &Capability{
		Prefix: "restore_path", Tool: "RestorePath", Permission: PermWrite, Name: "restore_path",
		Mutates: true,
		Summary: "lift the tombstone delete_path left: the content is exactly what it was",
		Translate: func(args []string, _ map[string]string) (Request, error) {
			if len(args) != 1 {
				return Request{}, fmt.Errorf("usage: restore_path <path>")
			}
			return Request{Target: args[0]}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			path := j.Request.Target
			if _, exists := j.World[path]; exists {
				return CapResult{}, fmt.Errorf("%s is present; there is no tombstone to lift", path)
			}
			blob, ok := j.Tombstone(path)
			if !ok {
				return CapResult{}, fmt.Errorf("no tombstone for %s in history", path)
			}
			text, err := j.Store.Get(blob)
			if err != nil {
				return CapResult{}, err
			}
			m := Mutation{
				Path: path, Args: j.Request.Args,
				Before: "", After: string(text), BeforeBlob: "", AfterBlob: blob,
			}
			return CapResult{Mutation: m, Changes: m.changes()}, nil
		},
		Inverse: func(m Mutation) (string, error) {
			if m.BeforeBlob == m.AfterBlob {
				return "", nil
			}
			return "delete_path " + m.Path, nil
		},
	})
}
